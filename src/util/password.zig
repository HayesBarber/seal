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

    pub fn read(self: *Password, io: std.Io, mode: enum { once, confirm }) !void {
        const fd = posix.openat(std.c.AT.FDCWD, "/dev/tty", .{ .ACCMODE = .RDWR, .CLOEXEC = true, .NOCTTY = true }, 0) catch return error.NoControllingTerminal;
        const tty: std.Io.File = .{ .handle = fd, .flags = .{ .nonblocking = false } };
        defer tty.close(io);
        var terminal: Terminal = .{ .fd = fd };
        try self.prompt(&terminal, mode == .confirm);
    }

    fn prompt(self: *Password, terminal: anytype, confirm: bool) !void {
        errdefer self.clear();
        const saved = try terminal.hideEcho();
        const result = self.collect(terminal, confirm);
        try terminal.restore(saved);
        try result;
    }

    fn collect(self: *Password, terminal: anytype, confirm: bool) !void {
        self.len = 0;
        try self.line(terminal, "Password: ");
        if (confirm) {
            var repeat: Password = .{};
            defer repeat.clear();
            try repeat.line(terminal, "Confirm password: ");
            if (!std.mem.eql(u8, self.bytes[0..self.len], repeat.bytes[0..repeat.len])) return error.PasswordMismatch;
        }
    }

    fn line(self: *Password, terminal: anytype, message: []const u8) !void {
        try checkInterrupt();
        try terminal.write(message);
        defer terminal.write("\n") catch {};
        while (self.len < self.bytes.len) {
            const byte = try terminal.readByte();
            if (byte == '\n') {
                if (self.len == 0) return error.EmptyPassword;
                return;
            }
            self.bytes[self.len] = byte;
            self.len += 1;
        }
        return error.PasswordTooLong;
    }
};

const Terminal = struct {
    fd: c_int,

    fn hideEcho(self: Terminal) !posix.termios {
        const saved = try posix.tcgetattr(self.fd);
        var hidden = saved;
        hidden.lflag.ECHO = false;
        hidden.lflag.ECHONL = false;
        try posix.tcsetattr(self.fd, .NOW, hidden);
        return saved;
    }

    fn restore(self: Terminal, saved: posix.termios) !void {
        try posix.tcsetattr(self.fd, .NOW, saved);
    }

    fn write(self: Terminal, message: []const u8) !void {
        if (std.c.write(self.fd, message.ptr, message.len) != message.len) return error.PromptFailed;
    }

    fn readByte(self: Terminal) !u8 {
        var fds = [_]std.c.pollfd{.{ .fd = self.fd, .events = std.c.POLL.IN, .revents = 0 }};
        while (true) {
            try checkInterrupt();
            // A timeout also catches a signal delivered just before poll.
            const ready = std.c.poll(&fds, 1, 100);
            if (ready == 0) continue;
            if (ready < 0) {
                try checkInterrupt();
                return error.PromptFailed;
            }
            var byte: [1]u8 = undefined;
            defer std.crypto.secureZero(u8, &byte);
            if (std.c.read(self.fd, &byte, 1) != 1) {
                try checkInterrupt();
                return error.PromptFailed;
            }
            return byte[0];
        }
    }
};

test "password prompts preserve spaces and restore echo after success or failure" {
    const FakeTerminal = struct {
        echo: bool = true,
        input: []const u8,

        fn hideEcho(self: *@This()) !bool {
            const saved = self.echo;
            self.echo = false;
            return saved;
        }

        fn restore(self: *@This(), saved: bool) !void {
            self.echo = saved;
        }

        fn write(self: *@This(), _: []const u8) !void {
            try testing.expect(!self.echo);
        }

        fn readByte(self: *@This()) !u8 {
            try testing.expect(!self.echo);
            if (self.input.len == 0) return error.Interrupted;
            defer self.input = self.input[1..];
            return self.input[0];
        }
    };

    var terminal = FakeTerminal{ .input = " a \n a \na\nb\n\npartial" };
    var password: Password = .{};
    defer password.clear();
    try password.prompt(&terminal, true);
    try testing.expectEqualStrings(" a ", password.bytes[0..password.len]);
    try testing.expect(terminal.echo);
    try testing.expectError(error.PasswordMismatch, password.prompt(&terminal, true));
    try testing.expect(terminal.echo);
    try testing.expectError(error.EmptyPassword, password.prompt(&terminal, false));
    try testing.expect(terminal.echo);
    try testing.expectError(error.Interrupted, password.prompt(&terminal, false));
    try testing.expect(terminal.echo);
    try testing.expectEqual(0, password.len);
}
