const zli = @import("zli");
const Source = @import("../files/source.zig").Source;
const Transfer = @import("../files/transfer.zig").Transfer;
const terminal = @import("../util/password.zig");
const Batch = @import("../codec/crypto.zig").Batch;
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

    const signals = terminal.Interrupts.install();
    defer signals.restore();
    const source = try Source.open(.cwd(), ctx.io, path);
    defer source.close();

    var password: terminal.Password = .{};
    defer password.clear();
    try password.read(ctx.io, .confirm);
    var batch = Batch.init(ctx.allocator, ctx.io, password.bytes[0..password.len]);
    defer batch.deinit();

    var transfer = try Transfer.init(&source);
    defer transfer.deinit();
    var name: Name = undefined;
    try transfer.encrypt(&batch);
    const result = if (ctx.flag("obfuscate", bool))
        try transfer.publishObfuscated(&name)
    else
        try transfer.publishDefault(&name);
    output.printPath(ctx.writer, path, result) catch return error.OutputExistsButReportingFailed;
}
