const std = @import("std");
const Io = std.Io;
const testing = std.testing;

const Source = @import("source.zig").Source;
const temporary = @import("temporary.zig");
const Temporary = temporary.Temporary;
const password = @import("../util/password.zig");
const stream = @import("../codec/stream.zig");
const crypto = @import("../codec/crypto.zig");
const format = @import("../codec/format.zig");

pub const Name = [format.max_private_metadata_bytes]u8;

pub const Transfer = struct {
    stage: Temporary,
    read_buf: [16384]u8 = undefined,
    write_buf: [16384]u8 = undefined,

    pub fn init(source: *const Source) !Transfer {
        try password.checkInterrupt();
        return .{ .stage = try Temporary.create(source) };
    }

    pub fn deinit(self: *Transfer) void {
        defer self.stage.cleanup();
        std.crypto.secureZero(u8, &self.read_buf);
        std.crypto.secureZero(u8, &self.write_buf);
    }

    fn reader(self: *Transfer) Io.File.Reader {
        const source = self.stage.source;
        return source.file.reader(source.io, &self.read_buf);
    }

    fn writer(self: *Transfer) Io.File.Writer {
        return self.stage.file.?.writerStreaming(self.stage.source.io, &self.write_buf);
    }

    pub fn encrypt(self: *Transfer, batch: *crypto.Batch) !void {
        const source = self.stage.source;
        var input = self.reader();
        var output = self.writer();
        try stream.encrypt(batch, &input.interface, &output.interface, .{
            .filename = source.name,
            .size = @intCast(source.initial.size),
        });
        try self.stage.finish(&output);
    }

    /// Return the authenticated basename in dest after verifying the entire input.
    pub fn decrypt(self: *Transfer, batch: *crypto.Batch, dest: *Name) ![]const u8 {
        var input = self.reader();
        var output = self.writer();
        const meta = try stream.decrypt(batch, &input.interface, &output.interface, dest);
        try self.stage.finish(&output);
        return meta.filename;
    }

    pub fn publish(self: *Transfer, name: []const u8) !void {
        try self.stage.publish(name);
    }

    pub fn publishDefault(self: *Transfer, dest: *Name) ![]const u8 {
        const name = try std.fmt.bufPrint(dest, "{s}.seal", .{self.stage.source.name});
        try self.publish(name);
        return name;
    }

    pub fn publishObfuscated(self: *Transfer, dest: *Name) ![]const u8 {
        return publishRandom(&self.stage, dest, temporary.randomName);
    }
};

fn publishRandom(stage: *Temporary, dest: *Name, generate: *const fn (Io) anyerror![32]u8) ![]const u8 {
    while (true) {
        dest[0..32].* = try generate(stage.source.io);
        stage.publish(dest[0..32]) catch |err| switch (err) {
            error.PathAlreadyExists => continue,
            else => return err,
        };
        return dest[0..32];
    }
}

test "single-file transfers keep both sources and restore authenticated names" {
    const io = testing.io;
    var tmp = testing.tmpDir(.{});
    defer tmp.cleanup();
    const dir = tmp.dir;
    var batch = crypto.Batch.init(testing.allocator, io, "example");
    defer batch.deinit();
    var name: Name = undefined;
    var buf: [65537]u8 = undefined;
    const content: [65537]u8 = @splat(23);
    for ([_]bool{ false, true }) |obfuscate| {
        const data = if (!obfuscate) content[0..0] else content[0..];
        try dir.writeFile(io, .{ .sub_path = "note.txt", .data = data });
        const source = try Source.open(dir, io, "note.txt");
        defer source.close();
        var encrypted_name: Name = undefined;
        var encryption = try Transfer.init(&source);
        defer encryption.deinit();
        try encryption.encrypt(&batch);
        const encrypted = if (obfuscate) try encryption.publishObfuscated(&encrypted_name) else try encryption.publishDefault(&encrypted_name);
        if (!obfuscate) {
            try testing.expectEqualStrings("note.txt.seal", encrypted);
            var duplicate = try Transfer.init(&source);
            defer duplicate.deinit();
            try duplicate.encrypt(&batch);
            try testing.expectError(error.PathAlreadyExists, duplicate.publishDefault(&name));
        } else {
            try testing.expectEqual(32, encrypted.len);
            for (encrypted) |c| try testing.expect(std.ascii.isHex(c) and !std.ascii.isUpper(c));
        }
        try testing.expectEqualSlices(u8, data, try dir.readFile(io, "note.txt", &buf));
        const sealed = try Source.open(dir, io, encrypted);
        defer sealed.close();
        var restoration = try Transfer.init(&sealed);
        defer restoration.deinit();
        const restored = try restoration.decrypt(&batch, &name);
        try testing.expectEqualStrings("note.txt", restored);
        try testing.expectError(error.PathAlreadyExists, restoration.publish(restored));
        try dir.rename("note.txt", dir, "saved", io);
        try restoration.publish(restored);
        try testing.expectEqualSlices(u8, data, try dir.readFile(io, "note.txt", &buf));
        try sealed.check();
        try dir.deleteFile(io, "saved");
        if (obfuscate) {
            try dir.deleteFile(io, "note.txt");
            const file = try dir.openFile(io, encrypted, .{ .mode = .read_write });
            defer file.close(io);
            const offset: u64 = @intCast(sealed.initial.size - 1);
            try testing.expectEqual(1, try file.readPositionalAll(io, buf[0..1], offset));
            buf[0] ^= 1;
            try file.writePositionalAll(io, buf[0..1], offset);
            const damaged = try Source.open(dir, io, encrypted);
            defer damaged.close();
            var invalid = try Transfer.init(&damaged);
            defer invalid.deinit();
            try testing.expectError(error.AuthenticationFailed, invalid.decrypt(&batch, &name));
            try testing.expectError(error.FileNotFound, dir.access(io, "note.txt", .{}));
        }
    }
}

test "retry an obfuscated name only on a conflict" {
    const Names = struct {
        var calls: usize = 0;
        fn next(_: Io) ![32]u8 {
            calls += 1;
            return if (calls == 1) @splat('a') else @splat('b');
        }
    };
    var tmp = testing.tmpDir(.{});
    defer tmp.cleanup();
    const io = testing.io;
    const existing: [32]u8 = @splat('a');
    try tmp.dir.writeFile(io, .{ .sub_path = &existing, .data = "source" });
    const source = try Source.open(tmp.dir, io, &existing);
    defer source.close();
    var stage = try Temporary.create(&source);
    defer stage.cleanup();
    var buf: [64]u8 = undefined;
    var writer = stage.file.?.writer(io, &buf);
    try stage.finish(&writer);
    var dest: Name = undefined;
    const expected: [32]u8 = @splat('b');
    try testing.expectEqualStrings(&expected, try publishRandom(&stage, &dest, Names.next));
    try testing.expectEqualStrings("source", try tmp.dir.readFile(io, &existing, &buf));
}
