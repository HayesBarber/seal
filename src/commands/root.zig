const std = @import("std");
const zli = @import("zli");

pub fn run(init: std.process.Init) !void {
    var output: [1024]u8 = undefined;
    var input: [1024]u8 = undefined;
    var writer = std.Io.File.Writer.init(.stdout(), init.io, &output);
    var reader = std.Io.File.Reader.init(.stdin(), init.io, &input);
    const root = try zli.Command.init(.{
        .allocator = init.gpa,
        .environ_map = init.environ_map,
        .io = init.io,
        .writer = &writer.interface,
        .reader = &reader.interface,
    }, .{
        .name = "seal",
        .description = "Encrypt and decrypt files",
    }, showHelp);
    var args = init.minimal.args.iterate();
    root.runAndExit(&args, .{});
}

fn showHelp(ctx: zli.CommandContext) !void {
    try ctx.command.printHelp();
}
