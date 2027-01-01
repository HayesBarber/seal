const std = @import("std");
const Io = std.Io;
const testing = std.testing;

const Source = @import("source.zig").Source;
const password = @import("../util/password.zig");

pub fn randomName(io: Io) ![32]u8 {
    var bytes: [16]u8 = undefined;
    try io.randomSecure(&bytes);
    return std.fmt.bytesToHex(bytes, .lower);
}

pub const Temporary = struct {
    source: *const Source,
    name: [32]u8,
    file: ?Io.File,
    published: bool = false,

    pub fn create(source: *const Source) !Temporary {
        const name = try randomName(source.io);
        const file = try source.dir.createFile(source.io, &name, .{
            .exclusive = true,
            .permissions = .fromMode(0o600),
        });
        return .{ .source = source, .name = name, .file = file };
    }

    pub fn cleanup(self: *Temporary) void {
        const source = self.source;
        if (self.file) |file| file.close(source.io);
        if (!self.published) {
            source.dir.deleteFile(source.io, &self.name) catch |err| {
                var path: [std.fs.max_path_bytes]u8 = undefined;
                const len = source.dir.realPath(source.io, &path) catch 0;
                std.debug.print("Cannot remove temporary file {s}/{s}: {s}\n", .{ path[0..len], self.name, @errorName(err) });
            };
        }
    }

    pub fn finish(self: *Temporary, writer: *Io.File.Writer) !void {
        try writer.interface.flush();
        const file = self.file.?;
        const io = self.source.io;
        try file.sync(io);
        file.close(io);
        self.file = null;
    }

    pub fn publish(self: *Temporary, dest: []const u8) !void {
        const source = self.source;
        std.debug.assert(self.file == null);
        if (std.mem.eql(u8, dest, source.name) or std.mem.eql(u8, dest, &self.name)) return error.PathAlreadyExists;
        try source.check();
        try password.checkInterrupt();
        try source.dir.renamePreserve(&self.name, source.dir, dest, source.io);
        self.published = true;
    }
};

test "exclusive rename preserves a conflicting destination and detects a changed input" {
    const io = testing.io;
    var tmp = testing.tmpDir(.{});
    defer tmp.cleanup();
    try tmp.dir.writeFile(io, .{ .sub_path = "a", .data = "source" });
    try tmp.dir.writeFile(io, .{ .sub_path = "b", .data = "existing" });
    const source = try Source.open(tmp.dir, io, "a");
    defer source.close();
    var stage = try Temporary.create(&source);
    defer stage.cleanup();
    var buf: [32]u8 = undefined;
    var writer = stage.file.?.writer(io, &buf);
    try writer.interface.writeAll("data");
    try stage.finish(&writer);
    const signals = password.Interrupts.install();
    try std.posix.raise(.INT);
    try testing.expectError(error.Interrupted, stage.publish("c"));
    signals.restore();
    try testing.expectError(error.PathAlreadyExists, stage.publish("b"));
    try testing.expectEqualStrings("existing", try tmp.dir.readFile(io, "b", &buf));
    try tmp.dir.writeFile(io, .{ .sub_path = "a", .data = "changed" });
    try testing.expectError(error.SourceChanged, stage.publish("c"));
}

test "a write error or sync error removes only the temporary output" {
    const Fail = struct {
        fn sync(_: ?*anyopaque, _: Io.File) Io.File.SyncError!void {
            return error.InputOutput;
        }

        fn write(_: ?*anyopaque, _: Io.File, _: []const u8, _: []const []const u8, _: usize, _: u64) Io.File.WritePositionalError!usize {
            return error.NoSpaceLeft;
        }
    };
    var tmp = testing.tmpDir(.{});
    defer tmp.cleanup();
    const io = testing.io;
    try tmp.dir.writeFile(io, .{ .sub_path = "source", .data = "input" });
    for ([_]bool{ true, false }) |fail_sync| {
        var backend = io.vtable.*;
        if (fail_sync) backend.fileSync = Fail.sync else backend.fileWritePositional = Fail.write;
        const failing: Io = .{ .userdata = io.userdata, .vtable = &backend };
        const source = try Source.open(tmp.dir, failing, "source");
        defer source.close();
        var stage = try Temporary.create(&source);
        var buf: [32]u8 = undefined;
        {
            defer stage.cleanup();
            var writer = stage.file.?.writer(failing, &buf);
            try writer.interface.writeAll("data");
            try testing.expectError(if (fail_sync) error.InputOutput else error.WriteFailed, stage.finish(&writer));
        }
        try testing.expectError(error.FileNotFound, tmp.dir.access(io, &stage.name, .{}));
        try testing.expectEqualStrings("input", try tmp.dir.readFile(io, "source", &buf));
    }
}
