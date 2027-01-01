const std = @import("std");
const Io = std.Io;
const testing = std.testing;

fn snapshot(dir: Io.Dir, name: []const u8) !std.c.Stat {
    const path = try std.posix.toPosixPath(name);
    var stat: std.c.Stat = undefined;
    if (std.c.fstatat(dir.handle, &path, &stat, std.c.AT.SYMLINK_NOFOLLOW) != 0) return error.SourceUnavailable;
    if (!std.c.S.ISREG(stat.mode)) return error.RegularFileRequired;
    return stat;
}

pub const Source = struct {
    io: Io,
    dir: Io.Dir,
    name: []const u8,
    file: Io.File,
    initial: std.c.Stat,

    pub fn open(base: Io.Dir, io: Io, path: []const u8) !Source {
        const name = std.fs.path.basename(path);
        if (name.len == 0 or path[path.len - 1] == '/') return error.RegularFileRequired;
        const dir = try base.openDir(io, std.fs.path.dirname(path) orelse ".", .{});
        errdefer dir.close(io);
        const initial = try snapshot(dir, name);
        const fd = try std.posix.openat(dir.handle, name, .{ .NOFOLLOW = true, .NONBLOCK = true, .CLOEXEC = true }, 0);
        const file: Io.File = .{ .handle = fd, .flags = .{ .nonblocking = true } };
        errdefer file.close(io);
        const source: Source = .{ .io = io, .dir = dir, .name = name, .file = file, .initial = initial };
        try source.check();
        return source;
    }

    pub fn close(self: Source) void {
        self.file.close(self.io);
        self.dir.close(self.io);
    }

    fn verify(self: Source, stat: std.c.Stat) !void {
        const old = self.initial;
        if (!std.c.S.ISREG(stat.mode) or stat.dev != old.dev or stat.ino != old.ino or stat.size != old.size or
            !std.meta.eql(stat.mtimespec, old.mtimespec) or !std.meta.eql(stat.ctimespec, old.ctimespec)) return error.SourceChanged;
    }

    fn check(self: Source) !void {
        var stat: std.c.Stat = undefined;
        if (std.c.fstat(self.file.handle, &stat) != 0) return error.SourceUnavailable;
        try self.verify(stat);
        try self.verify(try snapshot(self.dir, self.name));
    }
};

extern "c" fn mkfifoat(fd: c_int, name: [*:0]const u8, mode: std.c.mode_t) c_int;

test "reject directories, symbolic links, FIFOs and replaced sources" {
    const io = testing.io;
    var tmp = testing.tmpDir(.{});
    defer tmp.cleanup();
    const dir = tmp.dir;
    try dir.writeFile(io, .{ .sub_path = "a", .data = "a" });
    try dir.symLink(io, "a", "link", .{});
    try testing.expectEqual(0, mkfifoat(dir.handle, "pipe", 0o600));
    for ([_][]const u8{ ".", "link", "pipe" }) |path| {
        try testing.expectError(error.RegularFileRequired, Source.open(dir, io, path));
    }
    const source = try Source.open(dir, io, "a");
    defer source.close();
    try dir.rename("a", dir, "b", io);
    try dir.writeFile(io, .{ .sub_path = "a", .data = "b" });
    try testing.expectError(error.SourceChanged, source.check());
}

const password = @import("../util/password.zig");

fn randomName(io: Io) ![32]u8 {
    var bytes: [16]u8 = undefined;
    try io.randomSecure(&bytes);
    return std.fmt.bytesToHex(bytes, .lower);
}

const Temporary = struct {
    source: *const Source,
    name: [32]u8,
    file: ?Io.File,
    published: bool = false,

    fn create(source: *const Source) !Temporary {
        const name = try randomName(source.io);
        const file = try source.dir.createFile(source.io, &name, .{
            .exclusive = true,
            .permissions = .fromMode(0o600),
        });
        return .{ .source = source, .name = name, .file = file };
    }

    fn cleanup(self: *Temporary) void {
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

    fn finish(self: *Temporary, writer: *Io.File.Writer) !void {
        try writer.interface.flush();
        const file = self.file.?;
        const io = self.source.io;
        try file.sync(io);
        file.close(io);
        self.file = null;
    }

    fn publish(self: *Temporary, dest: []const u8) !void {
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
