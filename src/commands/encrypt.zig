const zli = @import("zli");
const single_file = @import("../files/single_file.zig");
const Name = @import("../files/transfer.zig").Name;
const output = @import("../cli/output.zig");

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
    if (ctx.positional_args.len != 1) return error.ExpectedOneFile;
    const path = ctx.positional_args[0];
    var name: Name = undefined;
    const result = try single_file.run(ctx.io, ctx.allocator, path, if (ctx.flag("obfuscate", bool)) .obfuscate else .encrypt, &name);
    output.printPath(ctx.writer, path, result) catch return error.OutputExistsButReportingFailed;
}
