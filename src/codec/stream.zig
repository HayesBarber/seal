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
pub fn encrypt(batch: *crypto.Batch, input: *Reader, output: *Writer, metadata: format.Metadata) !void {
    const header = try batch.freshHeader();
    try writeStream(batch, input, output, metadata, header);
}

fn writeStream(batch: *crypto.Batch, input: *Reader, output: *Writer, metadata: format.Metadata, header: format.Header) !void {
    var ad: [format.limit + 2]u8 = undefined;
    const line = header.encode(ad[0..format.limit]);
    const buffer = try batch.allocator.alloc(u8, chunk_size);
    defer batch.allocator.free(buffer);
    defer std.crypto.secureZero(u8, buffer);
    const json = try metadata.encode(buffer[0..format.limit]);
    std.mem.writeInt(u16, ad[line.len..][0..2], @intCast(json.len), .big);
    var records: crypto.Records = .{
        .key = try batch.keyFor(header.salt),
        .prefix = header.nonce_prefix,
        .associated_data = ad[0 .. line.len + 2],
    };
    defer std.crypto.secureZero(u8, &records.key);
    try output.writeAll(records.associated_data);
    try writeRecord(output, &records, 0, buffer[0..json.len]);

    var remaining = metadata.size;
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
        const len = try format.length(bytes[start..][0..2].*);
        const count: usize = std.math.divCeil(usize, size, chunk_size) catch unreachable;
        try testing.expectEqual(start + 2 + len + 16 + size + count * 16, bytes.len);
    }
    var output = Writer.fixed(&buf);
    var short = Reader.fixed("");
    try testing.expectError(error.EndOfStream, encrypt(&batch, &short, &output, .{ .filename = "a", .size = 1 }));
    var long = Reader.fixed("ab");
    try testing.expectError(error.TrailingData, encrypt(&batch, &long, &output, .{ .filename = "a", .size = 1 }));
}
