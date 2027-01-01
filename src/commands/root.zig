const std = @import("std");
const zli = @import("zli");

const encrypt = @import("encrypt.zig");
const decrypt = @import("decrypt.zig");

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
    try root.addCommand(try encrypt.command(options));
    try root.addCommand(try decrypt.command(options));
    return root;
}

fn showHelp(ctx: zli.CommandContext) !void {
    try ctx.command.printHelp();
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
