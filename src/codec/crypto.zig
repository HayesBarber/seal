const std = @import("std");
const Header = @import("format.zig").Header;
const testing = std.testing;
const Cipher = std.crypto.aead.chacha_poly.XChaCha20Poly1305;
pub const Tag = [Cipher.tag_length]u8;
pub const Key = [Cipher.key_length]u8;

/// The caller keeps password bytes alive until all tasks finish.
pub const Batch = struct {
    allocator: std.mem.Allocator,
    io: std.Io,
    password: []const u8,
    mutex: std.Io.Mutex = .init,
    salt: ?[16]u8 = null,
    keys: std.AutoArrayHashMapUnmanaged([16]u8, Key) = .empty,

    pub fn init(allocator: std.mem.Allocator, io: std.Io, password: []const u8) Batch {
        return .{ .allocator = allocator, .io = io, .password = password };
    }

    pub fn deinit(self: *Batch) void {
        for (self.keys.values()) |*key| std.crypto.secureZero(u8, key);
        self.keys.deinit(self.allocator);
        self.* = undefined;
    }

    pub fn freshHeader(self: *Batch) !Header {
        var prefix: [16]u8 = undefined;
        try self.io.randomSecure(&prefix);
        try self.mutex.lock(self.io);
        defer self.mutex.unlock(self.io);
        if (self.salt == null) {
            var salt: [16]u8 = undefined;
            try self.io.randomSecure(&salt);
            self.salt = salt;
        }
        return .{ .salt = self.salt.?, .nonce_prefix = prefix };
    }

    pub fn keyFor(self: *Batch, salt: [16]u8) !Key {
        // Serialize derivations. Each scrypt call allocates 128 * r * N bytes (256 MiB) for its main buffer.
        try self.mutex.lock(self.io);
        defer self.mutex.unlock(self.io);
        if (self.keys.get(salt)) |key| return key;
        var key: Key = undefined;
        defer std.crypto.secureZero(u8, &key);
        try std.crypto.pwhash.scrypt.kdf(self.allocator, &key, self.password, &salt, .{ .ln = 18, .r = 8, .p = 1 });
        try self.keys.put(self.allocator, salt, key);
        return key;
    }
};

pub const Records = struct {
    key: Key,
    prefix: [16]u8,
    associated_data: []const u8,

    fn nonce(self: *const Records, index: u64) [24]u8 {
        var bytes: [24]u8 = undefined;
        bytes[0..16].* = self.prefix;
        std.mem.writeInt(u64, bytes[16..], index, .big);
        return bytes;
    }

    pub fn encrypt(self: *const Records, index: u64, bytes: []u8) Tag {
        var tag: Tag = undefined;
        Cipher.encrypt(bytes, &tag, bytes, self.associated_data, self.nonce(index), self.key);
        return tag;
    }

    pub fn decrypt(self: *const Records, index: u64, bytes: []u8, tag: Tag) !void {
        try Cipher.decrypt(bytes, bytes, tag, self.associated_data, self.nonce(index), self.key);
    }
};

test "batch reuses a key and generates a fresh prefix" {
    var batch = Batch.init(testing.allocator, testing.io, "seal");
    defer batch.deinit();
    const a = try batch.freshHeader();
    const b = try batch.freshHeader();
    try testing.expectEqual(a.salt, b.salt);
    try testing.expect(!std.mem.eql(u8, &a.nonce_prefix, &b.nonce_prefix));
    const salt: [16]u8 = @splat(0);
    const key = try batch.keyFor(salt);
    try testing.expectEqualStrings("8ee0a0e51109bec34df2a2fda37eacf2540af58de151c10d6f2413f8ae7e5cba", &std.fmt.bytesToHex(key, .lower));
    try testing.expectEqual(key, try batch.keyFor(salt));
    try testing.expectEqual(1, batch.keys.count());
}

test "record position determines the big-endian nonce" {
    const records: Records = .{ .key = @splat(0), .prefix = @splat(1), .associated_data = "header" };
    const bytes = records.nonce(0x0102030405060708);
    try testing.expectEqualSlices(u8, &.{ 1, 2, 3, 4, 5, 6, 7, 8 }, bytes[16..]);
    var data = "seal".*;
    const tag = records.encrypt(2, &data);
    try testing.expectError(error.AuthenticationFailed, records.decrypt(1, &data, tag));
}
