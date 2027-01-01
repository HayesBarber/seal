const std = @import("std");
const zli = @import("zli");

pub fn run(init: std.process.Init) !void {
    var output: [1024]u8 = undefined;
    var input: [1024]u8 = undefined;
    var writer = std.Io.File.Writer.init(.stdout(), init.io, &output);
    var reader = std.Io.File.Reader.init(.stdin(), init.io, &input);
    var diagnostics: [1024]u8 = undefined;
    var errors = std.Io.File.Writer.init(.stderr(), init.io, &diagnostics);
    const options: zli.InitOptions = .{
        .error_writer = &errors.interface,
        .allocator = init.gpa,
        .environ_map = init.environ_map,
        .io = init.io,
        .writer = &writer.interface,
        .reader = &reader.interface,
    };
    const root = try command(options);
    var args = init.minimal.args.iterate();
    root.runAndExit(&args, .{});
}

fn command(options: zli.InitOptions) !*zli.Command {
    const root = try zli.Command.init(options, .{
        .name = "seal",
        .description = "Encrypt and decrypt files",
    }, showHelp);
    try root.addCommand(try @import("encrypt.zig").command(options));
    try root.addCommand(try @import("decrypt.zig").command(options));
    return root;
}

fn showHelp(ctx: zli.CommandContext) !void {
    try ctx.command.printHelp();
}

const files = @import("../files/transfer.zig");
const terminal = @import("../util/password.zig");
const Batch = @import("../codec/crypto.zig").Batch;

pub fn runFile(ctx: zli.CommandContext, operation: files.Operation) !void {
    if (ctx.positional_args.len != 1) return error.ExpectedOneFile;
    const path = ctx.positional_args[0];
    const signals = terminal.Interrupts.install();
    defer signals.restore();
    const source = try files.Source.open(.cwd(), ctx.io, path);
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

test "root and command help and invalid operands" {
    const Case = struct { args: []const [*:0]const u8, expected: u8, contains: []const u8 };
    const cases = [_]Case{
        .{ .args = &.{ "seal", "--help" }, .expected = 0, .contains = "encrypt" },
        .{ .args = &.{ "seal", "--help" }, .expected = 0, .contains = "decrypt" },
        .{ .args = &.{ "seal", "encrypt", "--help" }, .expected = 0, .contains = "obfuscate" },
        .{ .args = &.{ "seal", "encrypt" }, .expected = 1, .contains = "" },
        .{ .args = &.{ "seal", "decrypt", "a", "b" }, .expected = 1, .contains = "" },
        .{ .args = &.{ "seal", "decrypt", "-o", "a" }, .expected = 1, .contains = "" },
        .{ .args = &.{ "seal", "encrypt", "-o", "." }, .expected = 1, .contains = "RegularFileRequired" },
    };
    for (cases) |case| {
        var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
        defer arena.deinit();
        var buf: [4096]u8 = undefined;
        var writer = std.Io.Writer.fixed(&buf);
        var reader = std.Io.Reader.fixed("");
        const root = try command(.{ .allocator = arena.allocator(), .io = std.testing.io, .writer = &writer, .reader = &reader });
        var args = std.process.Args.iterate(.{ .vector = case.args });
        try std.testing.expectEqual(case.expected, root.run(&args, .{}));
        try std.testing.expect(std.mem.indexOf(u8, writer.buffered(), case.contains) != null);
    }
}
