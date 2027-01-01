const zli = @import("zli");

pub fn command(options: zli.InitOptions) !*zli.Command {
    const cmd = try zli.Command.init(options, .{
        .name = "decrypt",
        .description = "Restore one file and keep the encrypted copy",
    }, run);
    try cmd.addPositionalArg(.{ .name = "file", .description = "File to decrypt", .required = true });
    return cmd;
}

fn run(ctx: zli.CommandContext) !void {
    try @import("root.zig").runFile(ctx, .decrypt);
}
