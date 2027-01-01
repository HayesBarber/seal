const std = @import("std");
const format = @import("format.zig");
const crypto = @import("crypto.zig");
const Reader = std.Io.Reader;
const Writer = std.Io.Writer;
const testing = std.testing;
const chunk_size = 65536;

fn requireEnd(input: *Reader) !void {
    _ = input.peekByte() catch |err| switch (err) {
        error.EndOfStream => return,
        else => return err,
    };
    return error.TrailingData;
}

fn writeRecord(output: *Writer, records: *const crypto.Records, index: u64, bytes: []u8) !void {
    const tag = records.encrypt(index, bytes);
    try output.writeAll(bytes);
    try output.writeAll(&tag);
}

/// Discard the destination on any error. The caller owns the final flush.
pub fn encrypt(batch: *crypto.Batch, input: *Reader, output: *Writer, private_metadata: format.PrivateMetadata) !void {
    const header = try batch.freshHeader();
    try writeStream(batch, input, output, private_metadata, header);
}

fn writeStream(batch: *crypto.Batch, input: *Reader, output: *Writer, private_metadata: format.PrivateMetadata, header: format.Header) !void {
    var ad: [format.max_header_bytes + 2]u8 = undefined;
    const line = header.encode(ad[0..format.max_header_bytes]);
    const buffer = try batch.allocator.alloc(u8, chunk_size);
    defer batch.allocator.free(buffer);
    defer std.crypto.secureZero(u8, buffer);
    const json = try private_metadata.encode(buffer[0..format.max_private_metadata_bytes]);
    std.mem.writeInt(u16, ad[line.len..][0..2], @intCast(json.len), .big);
    var records: crypto.Records = .{
        .key = try batch.keyFor(header.salt),
        .prefix = header.nonce_prefix,
        .associated_data = ad[0 .. line.len + 2],
    };
    defer std.crypto.secureZero(u8, &records.key);
    try output.writeAll(records.associated_data);
    try writeRecord(output, &records, 0, buffer[0..json.len]);

    var remaining = private_metadata.size;
    var index: u64 = 0;
    while (remaining > 0) {
        const chunk = buffer[0..@min(remaining, chunk_size)];
        try input.readSliceAll(chunk);
        index += 1;
        try writeRecord(output, &records, index, chunk);
        remaining -= chunk.len;
    }
    try requireEnd(input);
}

test "writer emits exactly one tag per record and requires the declared size" {
    var batch = crypto.Batch.init(testing.allocator, testing.io, "test");
    defer batch.deinit();
    const data: [chunk_size + 1]u8 = @splat(42);
    var buf: [chunk_size + 512]u8 = undefined;
    for ([_]usize{ 0, 65535, 65536, 65537 }) |size| {
        var input = Reader.fixed(data[0..size]);
        var output = Writer.fixed(&buf);
        try encrypt(&batch, &input, &output, .{ .filename = "a", .size = size });
        const bytes = output.buffered();
        const start = std.mem.indexOfScalar(u8, bytes, '\n').? + 1;
        const len = try format.privateMetadataLength(bytes[start..][0..2].*);
        const count: usize = std.math.divCeil(usize, size, chunk_size) catch unreachable;
        try testing.expectEqual(start + 2 + len + 16 + size + count * 16, bytes.len);
    }
    var output = Writer.fixed(&buf);
    var short = Reader.fixed("");
    try testing.expectError(error.EndOfStream, encrypt(&batch, &short, &output, .{ .filename = "a", .size = 1 }));
    var long = Reader.fixed("ab");
    try testing.expectError(error.TrailingData, encrypt(&batch, &long, &output, .{ .filename = "a", .size = 1 }));
}

fn readRecord(input: *Reader, records: *const crypto.Records, index: u64, buf: []u8) !void {
    try input.readSliceAll(buf);
    var tag: crypto.Tag = undefined;
    try input.readSliceAll(&tag);
    try records.decrypt(index, buf, tag);
}

/// Keep the destination private until this call succeeds. The returned name borrows name_buf.
pub fn decrypt(batch: *crypto.Batch, input: *Reader, output: *Writer, name_buf: *[format.max_private_metadata_bytes]u8) !format.PrivateMetadata {
    var ad: [format.max_header_bytes + 2]u8 = undefined;
    var pos: usize = 0;
    while (pos < format.max_header_bytes) {
        ad[pos] = try input.takeByte();
        pos += 1;
        if (ad[pos - 1] == '\n') break;
    } else return error.InvalidHeader;
    const header = try format.Header.parse(batch.allocator, ad[0..pos]);
    const length_bytes = ad[pos..][0..2];
    try input.readSliceAll(length_bytes);
    const len = try format.privateMetadataLength(length_bytes.*);
    var records: crypto.Records = .{
        .key = try batch.keyFor(header.salt),
        .prefix = header.nonce_prefix,
        .associated_data = ad[0 .. pos + 2],
    };
    defer std.crypto.secureZero(u8, &records.key);
    const buffer = try batch.allocator.alloc(u8, chunk_size);
    defer batch.allocator.free(buffer);
    defer std.crypto.secureZero(u8, buffer);
    try readRecord(input, &records, 0, buffer[0..len]);
    const meta = try format.PrivateMetadata.parse(batch.allocator, buffer[0..len], name_buf);
    var remaining = meta.size;
    var index: u64 = 0;
    while (remaining > 0) {
        const chunk = buffer[0..@min(remaining, chunk_size)];
        index += 1;
        try readRecord(input, &records, index, chunk);
        try output.writeAll(chunk);
        remaining -= chunk.len;
    }
    try requireEnd(input);
    return meta;
}

fn readExample(batch: *crypto.Batch, bytes: []const u8, output: *Writer) !void {
    var name: [format.max_private_metadata_bytes]u8 = undefined;
    var input = Reader.fixed(bytes);
    _ = try decrypt(batch, &input, output, &name);
}

test "authenticate each record and require exact EOF" {
    var batch = crypto.Batch.init(testing.allocator, testing.io, "test");
    defer batch.deinit();
    const data: [2 * chunk_size]u8 = @splat(7);
    var storage: [data.len + 512]u8 = undefined;
    var input = Reader.fixed(&data);
    var encrypted = Writer.fixed(&storage);
    try encrypt(&batch, &input, &encrypted, .{ .filename = "example", .size = data.len });
    const bytes = encrypted.buffered();
    var plain: [data.len]u8 = undefined;
    var output = Writer.fixed(&plain);
    try readExample(&batch, bytes, &output);
    try testing.expectEqualSlices(u8, &data, output.buffered());
    output = Writer.fixed(&plain);
    var wrong = crypto.Batch.init(testing.allocator, testing.io, "wrong");
    defer wrong.deinit();
    try testing.expectError(error.AuthenticationFailed, readExample(&wrong, bytes, &output));

    const prefix = std.mem.indexOf(u8, bytes, "\"nonce_prefix\":\"").? + "\"nonce_prefix\":\"".len;
    const original = bytes[prefix];
    bytes[prefix] = if (original == 'A') 'B' else 'A';
    try testing.expectError(error.AuthenticationFailed, readExample(&batch, bytes, &output));
    bytes[prefix] = original;
    const stride = chunk_size + 16;
    const first = bytes.len - 2 * stride;
    bytes[first - 1] ^= 1;
    try testing.expectError(error.AuthenticationFailed, readExample(&batch, bytes, &output));
    bytes[first - 1] ^= 1;
    try testing.expectError(error.EndOfStream, readExample(&batch, bytes[0..first], &output));
    std.mem.swap([stride]u8, bytes[first..][0..stride], bytes[first + stride ..][0..stride]);
    try testing.expectError(error.AuthenticationFailed, readExample(&batch, bytes, &output));
    try testing.expectEqual(0, output.buffered().len);
    std.mem.swap([stride]u8, bytes[first..][0..stride], bytes[first + stride ..][0..stride]);
    bytes[bytes.len - 1] ^= 1;
    try testing.expectError(error.AuthenticationFailed, readExample(&batch, bytes, &output));
    try testing.expectEqual(chunk_size, output.buffered().len);
    bytes[bytes.len - 1] ^= 1;
    output = Writer.fixed(&plain);
    try testing.expectError(error.EndOfStream, readExample(&batch, bytes[0 .. bytes.len - 1], &output));
    output = Writer.fixed(&plain);
    storage[bytes.len] = 0;
    try testing.expectError(error.TrailingData, readExample(&batch, storage[0 .. bytes.len + 1], &output));
}

test "Seal v1 matches libsodium 1.0.22 in both directions" {
    // crypto_pwhash_scryptsalsa208sha256_ll("seal", zero salt, 262144, 8, 1)
    // crypto_aead_xchacha20poly1305_ietf_encrypt with prefix 0x01 repeated 16 times.
    // Record 0: {"filename":"YQ==","size":5}. Record 1: hello.
    const line = "{\"format\":\"SEAL\",\"version\":1,\"salt\":\"AAAAAAAAAAAAAAAAAAAAAA==\",\"nonce_prefix\":\"AQEBAQEBAQEBAQEBAQEBAQ==\"}\n\x00\x1c";
    const hex = "12b2933097560be77835ba17dab7ed4ef04430bc57c289e42ed2b37c1014d82a747f98e2152532c80a242628" ++
        "e5483db5e7301de223d5656292141bfdb7884ecb90";
    var expected: [line.len + hex.len / 2]u8 = undefined;
    @memcpy(expected[0..line.len], line);
    _ = try std.fmt.hexToBytes(expected[line.len..], hex);

    var batch = crypto.Batch.init(testing.allocator, testing.io, "seal");
    defer batch.deinit();
    var source = Reader.fixed(&expected);
    var name: [format.max_private_metadata_bytes]u8 = undefined;
    var plain: [5]u8 = undefined;
    var output = Writer.fixed(&plain);
    const meta = try decrypt(&batch, &source, &output, &name);
    try testing.expectEqualStrings("a", meta.filename);
    try testing.expectEqual(5, meta.size);
    try testing.expectEqualStrings("hello", output.buffered());

    var input = Reader.fixed("hello");
    var bytes: [expected.len]u8 = undefined;
    var writer = Writer.fixed(&bytes);
    try writeStream(&batch, &input, &writer, meta, .{ .salt = @splat(0), .nonce_prefix = @splat(1) });
    try testing.expectEqualSlices(u8, &expected, writer.buffered());
}
