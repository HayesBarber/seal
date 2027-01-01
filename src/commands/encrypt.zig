const zli = @import("zli");
const single_file = @import("single_file.zig");

pub fn command(options: zli.InitOptions) !*zli.Command {
    const cmd = try zli.Command.init(options, .{
        .name = "encrypt",
        .description = "Encrypt one file and keep the original",
    }, run);
    try cmd.addFlag(.{
        .name = "obfuscate",
        .shortcut = "o",
        .description = "Use a random filename without an extension",
        .type = .Bool,
        .default_value = .{ .Bool = false },
    });
    try cmd.addPositionalArg(.{ .name = "file", .description = "File to encrypt", .required = true });
    return cmd;
}

fn run(ctx: zli.CommandContext) !void {
    try single_file.run(ctx, if (ctx.flag("obfuscate", bool)) .obfuscate else .encrypt);
}
