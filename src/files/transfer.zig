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
