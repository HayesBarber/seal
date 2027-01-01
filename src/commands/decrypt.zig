const zli = @import("zli");
const single_file = @import("single_file.zig");

pub fn command(options: zli.InitOptions) !*zli.Command {
    const cmd = try zli.Command.init(options, .{
        .name = "decrypt",
        .description = "Restore one file and keep the encrypted copy",
    }, run);
    try cmd.addPositionalArg(.{ .name = "file", .description = "File to decrypt", .required = true });
    return cmd;
}

fn run(ctx: zli.CommandContext) !void {
    try single_file.run(ctx, .decrypt);
}
