const std = @import("std");
const zli = @import("zli");

const Source = @import("../files/source.zig").Source;
const files = @import("../files/transfer.zig");
const terminal = @import("../util/password.zig");
const Batch = @import("../codec/crypto.zig").Batch;

pub fn run(ctx: zli.CommandContext, operation: files.Operation) !void {
    if (ctx.positional_args.len != 1) return error.ExpectedOneFile;
    const path = ctx.positional_args[0];
    const signals = terminal.Interrupts.install();
    defer signals.restore();
    const source = try Source.open(.cwd(), ctx.io, path);
    defer source.close();
    var password: terminal.Password = .{};
    defer password.clear();
    try password.read(ctx.io, operation != .decrypt);
    var batch = Batch.init(ctx.allocator, ctx.io, password.bytes[0..password.len]);
    defer batch.deinit();
    var name: files.Name = undefined;
    const result = files.transfer(&source, &batch, operation, &name) catch |err| switch (err) {
        error.AuthenticationFailed => return error.IncorrectPasswordOrDamagedFile,
        else => return err,
    };
    printPath(ctx.writer, path, result) catch return error.OutputExistsButReportingFailed;
}

fn printPath(writer: *std.Io.Writer, path: []const u8, name: []const u8) !void {
    try writer.print("{s}{s}\n", .{ path[0 .. path.len - std.fs.path.basename(path).len], name });
    try writer.flush();
}

test "print the sibling path" {
    var buf: [128]u8 = undefined;
    var writer = std.Io.Writer.fixed(&buf);
    try printPath(&writer, "docs/a.txt", "docs.txt.seal");
    try std.testing.expectEqualStrings("docs/docs.txt.seal\n", writer.buffered());
}
