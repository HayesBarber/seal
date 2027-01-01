const std = @import("std");
const posix = std.posix;
const testing = std.testing;

var interrupted = std.atomic.Value(bool).init(false);

fn interrupt(_: posix.SIG) callconv(.c) void {
    interrupted.store(true, .monotonic);
}

pub const Interrupts = struct {
    const signals = [_]posix.SIG{ .INT, .TERM, .HUP, .QUIT, .TSTP };
    previous: [signals.len]posix.Sigaction,

    pub fn install() Interrupts {
        interrupted.store(false, .monotonic);
        var result: Interrupts = undefined;
        const action: posix.Sigaction = .{ .handler = .{ .handler = interrupt }, .mask = posix.sigemptyset(), .flags = 0 };
        for (signals, 0..) |sig, i| posix.sigaction(sig, &action, &result.previous[i]);
        return result;
    }

    pub fn restore(self: *const Interrupts) void {
        defer interrupted.store(false, .monotonic);
        for (signals, 0..) |sig, i| posix.sigaction(sig, &self.previous[i], null);
    }
};

pub fn checkInterrupt() !void {
    if (interrupted.load(.monotonic)) return error.Interrupted;
}

pub const Password = struct {
    bytes: [1024]u8 = undefined,
    len: usize = 0,

    pub fn clear(self: *Password) void {
        std.crypto.secureZero(u8, &self.bytes);
        self.len = 0;
    }

    pub fn read(self: *Password, io: std.Io, confirm: bool) !void {
        const fd = posix.openat(std.c.AT.FDCWD, "/dev/tty", .{ .ACCMODE = .RDWR, .CLOEXEC = true, .NOCTTY = true }, 0) catch return error.NoControllingTerminal;
        const tty: std.Io.File = .{ .handle = fd, .flags = .{ .nonblocking = false } };
        defer tty.close(io);
        try self.prompt(fd, confirm);
    }

    fn prompt(self: *Password, fd: c_int, confirm: bool) !void {
        errdefer self.clear();
        const saved = try posix.tcgetattr(fd);
        var hidden = saved;
        hidden.lflag.ECHO = false;
        hidden.lflag.ECHONL = false;
        try posix.tcsetattr(fd, .NOW, hidden);
        const result = self.collect(fd, confirm);
        try posix.tcsetattr(fd, .NOW, saved);
        try result;
    }

    fn collect(self: *Password, fd: c_int, confirm: bool) !void {
        self.len = 0;
        try self.line(fd, "Password: ");
        if (confirm) {
            var repeat: Password = .{};
            defer repeat.clear();
            try repeat.line(fd, "Confirm password: ");
            if (!std.mem.eql(u8, self.bytes[0..self.len], repeat.bytes[0..repeat.len])) return error.PasswordMismatch;
        }
    }

    fn line(self: *Password, fd: c_int, message: []const u8) !void {
        try checkInterrupt();
        if (std.c.write(fd, message.ptr, message.len) != message.len) return error.PromptFailed;
        defer _ = std.c.write(fd, "\n", 1);
        var fds = [_]std.c.pollfd{.{ .fd = fd, .events = std.c.POLL.IN, .revents = 0 }};
        while (true) {
            try checkInterrupt();
            // A timeout also catches a signal delivered just before poll.
            const ready = std.c.poll(&fds, 1, 100);
            if (ready == 0) continue;
            if (ready < 0) {
                try checkInterrupt();
                return error.PromptFailed;
            }
            const count = std.c.read(fd, self.bytes[self.len..].ptr, 1);
            if (count != 1) {
                try checkInterrupt();
                return error.PromptFailed;
            }
            if (self.bytes[self.len] == '\n') break;
            self.len += 1;
            if (self.len == self.bytes.len) return error.PasswordTooLong;
        }
        if (self.len == 0) return error.EmptyPassword;
    }
};

extern "c" fn openpty(master: *c_int, slave: *c_int, name: ?[*]u8, term: ?*std.c.termios, size: ?*anyopaque) c_int;

test "terminal preserves spaces, checks confirmation and restores echo" {
    var master: c_int = undefined;
    var slave: c_int = undefined;
    try testing.expectEqual(0, openpty(&master, &slave, null, null, null));
    defer _ = std.c.close(master);
    defer _ = std.c.close(slave);
    const saved = try posix.tcgetattr(slave);
    var password: Password = .{};
    defer password.clear();
    const input = " a \n a \na\nb\n\n";
    try testing.expectEqual(@as(isize, input.len), std.c.write(master, input, input.len));
    try password.prompt(slave, true);
    try testing.expectEqualStrings(" a ", password.bytes[0..password.len]);
    try testing.expectError(error.PasswordMismatch, password.prompt(slave, true));
    try testing.expectError(error.EmptyPassword, password.prompt(slave, false));
    interrupted.store(true, .monotonic);
    defer interrupted.store(false, .monotonic);
    try testing.expectError(error.Interrupted, password.prompt(slave, false));
    try testing.expectEqual(saved.lflag.ECHO, (try posix.tcgetattr(slave)).lflag.ECHO);
}
