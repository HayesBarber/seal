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

pub const Operation = enum { encrypt, obfuscate, decrypt };
pub const Name = [format.max_private_metadata_bytes]u8;

/// The returned basename borrows dest. Keep the source open through publication.
pub fn transfer(source: *const Source, batch: *crypto.Batch, operation: Operation, dest: *Name) ![]const u8 {
    try password.checkInterrupt();
    var stage = try Temporary.create(source);
    defer stage.cleanup();
    var read_buf: [16384]u8 = undefined;
    defer std.crypto.secureZero(u8, &read_buf);
    var write_buf: [16384]u8 = undefined;
    defer std.crypto.secureZero(u8, &write_buf);
    var reader = source.file.reader(source.io, &read_buf);
    var writer = stage.file.?.writerStreaming(source.io, &write_buf);
    const name = switch (operation) {
        .encrypt, .obfuscate => blk: {
            try stream.encrypt(batch, &reader.interface, &writer.interface, .{
                .filename = source.name,
                .size = @intCast(source.initial.size),
            });
            break :blk try std.fmt.bufPrint(dest, "{s}.seal", .{source.name});
        },
        .decrypt => (try stream.decrypt(batch, &reader.interface, &writer.interface, dest)).filename,
    };
    try stage.finish(&writer);
    if (operation == .obfuscate) {
        return publishRandom(&stage, dest, temporary.randomName);
    }
    try stage.publish(name);
    return name;
}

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
    for ([_]Operation{ .encrypt, .obfuscate }) |op| {
        const data = if (op == .encrypt) content[0..0] else content[0..];
        try dir.writeFile(io, .{ .sub_path = "note.txt", .data = data });
        const source = try Source.open(dir, io, "note.txt");
        defer source.close();
        var encrypted_name: Name = undefined;
        const encrypted = try transfer(&source, &batch, op, &encrypted_name);
        if (op == .encrypt) {
            try testing.expectEqualStrings("note.txt.seal", encrypted);
            try testing.expectError(error.PathAlreadyExists, transfer(&source, &batch, op, &name));
        } else {
            try testing.expectEqual(32, encrypted.len);
            for (encrypted) |c| try testing.expect(std.ascii.isHex(c) and !std.ascii.isUpper(c));
        }
        try testing.expectEqualSlices(u8, data, try dir.readFile(io, "note.txt", &buf));
        const sealed = try Source.open(dir, io, encrypted);
        defer sealed.close();
        try testing.expectError(error.PathAlreadyExists, transfer(&sealed, &batch, .decrypt, &name));
        try dir.rename("note.txt", dir, "saved", io);
        try testing.expectEqualStrings("note.txt", try transfer(&sealed, &batch, .decrypt, &name));
        try testing.expectEqualSlices(u8, data, try dir.readFile(io, "note.txt", &buf));
        try sealed.check();
        try dir.deleteFile(io, "saved");
        if (op == .obfuscate) {
            try dir.deleteFile(io, "note.txt");
            const file = try dir.openFile(io, encrypted, .{ .mode = .read_write });
            defer file.close(io);
            const offset: u64 = @intCast(sealed.initial.size - 1);
            try testing.expectEqual(1, try file.readPositionalAll(io, buf[0..1], offset));
            buf[0] ^= 1;
            try file.writePositionalAll(io, buf[0..1], offset);
            const damaged = try Source.open(dir, io, encrypted);
            defer damaged.close();
            try testing.expectError(error.AuthenticationFailed, transfer(&damaged, &batch, .decrypt, &name));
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
