const std = @import("std");
const base64 = std.base64.standard;
const testing = std.testing;
pub const max_header_bytes = 4096;
pub const max_private_metadata_bytes = 4096;

pub const Header = struct {
    salt: [16]u8,
    nonce_prefix: [16]u8,

    pub fn encode(self: Header, buf: *[max_header_bytes]u8) []const u8 {
        var salt: [24]u8 = undefined;
        var prefix: [24]u8 = undefined;
        return std.fmt.bufPrint(buf, "{{\"format\":\"SEAL\",\"version\":1,\"salt\":\"{s}\",\"nonce_prefix\":\"{s}\"}}\n", .{
            base64.Encoder.encode(&salt, &self.salt),
            base64.Encoder.encode(&prefix, &self.nonce_prefix),
        }) catch unreachable;
    }

    pub fn parse(allocator: std.mem.Allocator, bytes: []const u8) !Header {
        if (bytes.len > max_header_bytes or !std.mem.endsWith(u8, bytes, "}\n") or std.mem.indexOfScalar(u8, bytes, '\n') != bytes.len - 1) return error.InvalidHeader;
        const parsed = try parseObject(allocator, bytes[0 .. bytes.len - 1]);
        defer parsed.deinit();
        const obj = parsed.value.object;
        if (obj.count() != 4 or !std.mem.eql(u8, try string(obj, "format"), "SEAL")) return error.InvalidHeader;
        if (try number(obj, "version") != 1) return error.UnsupportedVersion;
        var result: Header = undefined;
        _ = try decode(&result.salt, try string(obj, "salt"), 16);
        _ = try decode(&result.nonce_prefix, try string(obj, "nonce_prefix"), 16);
        return result;
    }
};

pub fn privateMetadataLength(bytes: [2]u8) !u16 {
    const n = std.mem.readInt(u16, &bytes, .big);
    if (n == 0 or n > max_private_metadata_bytes) return error.InvalidLength;
    return n;
}

pub const PrivateMetadata = struct {
    filename: []const u8,
    size: u64,

    pub fn encode(self: PrivateMetadata, buf: *[max_private_metadata_bytes]u8) ![]const u8 {
        try checkName(self.filename);
        if (self.filename.len > max_private_metadata_bytes / 4 * 3) return error.InvalidLength;
        var name: [max_private_metadata_bytes]u8 = undefined;
        return std.fmt.bufPrint(buf, "{{\"filename\":\"{s}\",\"size\":{d}}}", .{
            base64.Encoder.encode(&name, self.filename), self.size,
        }) catch return error.InvalidLength;
    }

    pub fn parse(allocator: std.mem.Allocator, bytes: []const u8, name: *[max_private_metadata_bytes]u8) !PrivateMetadata {
        if (bytes.len > max_private_metadata_bytes) return error.InvalidLength;
        const parsed = try parseObject(allocator, bytes);
        defer parsed.deinit();
        const obj = parsed.value.object;
        const filename = try decode(name, try string(obj, "filename"), null);
        try checkName(filename);
        return .{ .filename = filename, .size = try number(obj, "size") };
    }
};

fn checkName(name: []const u8) !void {
    if (name.len == 0 or std.mem.indexOfAny(u8, name, "/\x00") != null or std.mem.eql(u8, name, ".") or std.mem.eql(u8, name, "..")) return error.InvalidName;
}

fn parseObject(allocator: std.mem.Allocator, bytes: []const u8) !std.json.Parsed(std.json.Value) {
    const parsed = try std.json.parseFromSlice(std.json.Value, allocator, bytes, .{ .parse_numbers = false });
    errdefer parsed.deinit();
    if (parsed.value != .object) return error.InvalidObject;
    return parsed;
}

fn string(obj: std.json.ObjectMap, field: []const u8) ![]const u8 {
    const value = obj.get(field) orelse return error.MissingField;
    if (value != .string) return error.InvalidString;
    return value.string;
}

fn number(obj: std.json.ObjectMap, field: []const u8) !u64 {
    const value = obj.get(field) orelse return error.MissingField;
    if (value != .number_string or !std.ascii.isDigit(value.number_string[0])) return error.InvalidNumber;
    return std.fmt.parseInt(u64, value.number_string, 10);
}

fn decode(buf: []u8, encoded: []const u8, expected: ?usize) ![]const u8 {
    const n = base64.Decoder.calcSizeForSlice(encoded) catch return error.InvalidBase64;
    if (n > buf.len or (expected != null and n != expected.?)) return error.InvalidBase64;
    base64.Decoder.decode(buf[0..n], encoded) catch return error.InvalidBase64;
    var canonical: [@max(max_header_bytes, max_private_metadata_bytes)]u8 = undefined;
    if (base64.Encoder.calcSize(n) > canonical.len) return error.InvalidBase64;
    if (!std.mem.eql(u8, encoded, base64.Encoder.encode(&canonical, buf[0..n]))) return error.InvalidBase64;
    return buf[0..n];
}

test "validate public header before key derivation" {
    const header: Header = .{ .salt = @splat(0), .nonce_prefix = @splat(1) };
    var buf: [max_header_bytes]u8 = undefined;
    const line = header.encode(&buf);
    try testing.expectEqualDeep(header, try Header.parse(testing.allocator, line));
    buf[std.mem.indexOfScalar(u8, line, '1').?] = '2';
    try testing.expectError(error.UnsupportedVersion, Header.parse(testing.allocator, line));
    try testing.expectError(error.DuplicateField, Header.parse(testing.allocator, "{\"salt\":1,\"salt\":2}\n"));
    try testing.expectError(error.InvalidBase64, decode(&buf, "YR==", null));
}

test "private metadata limits and basename checks" {
    var buf: [max_private_metadata_bytes]u8 = undefined;
    try testing.expectError(error.InvalidLength, privateMetadataLength(.{ 0, 0 }));
    try testing.expectError(error.InvalidLength, privateMetadataLength(.{ 16, 1 }));
    try testing.expectEqual(4096, try privateMetadataLength(.{ 16, 0 }));
    for ([_][]const u8{ "", "AA==", "Lw==", "Lg==", "Li4=" }) |bad| {
        const json = try std.fmt.bufPrint(&buf, "{{\"filename\":\"{s}\",\"size\":0}}", .{bad});
        var name: [max_private_metadata_bytes]u8 = undefined;
        try testing.expectError(error.InvalidName, PrivateMetadata.parse(testing.allocator, json, &name));
    }
    try testing.expectError(error.DuplicateField, PrivateMetadata.parse(testing.allocator, "{\"size\":1,\"size\":2}", &buf));
    const meta = try PrivateMetadata.parse(testing.allocator, "{\"filename\":\"/w==\",\"size\":18446744073709551615,\"extra\":true}", &buf);
    try testing.expectEqualStrings("\xff", meta.filename);
    try testing.expectEqual(std.math.maxInt(u64), meta.size);
}
