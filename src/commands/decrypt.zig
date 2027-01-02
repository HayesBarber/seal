const zli = @import("zli");
const Source = @import("../files/source.zig").Source;
const Transfer = @import("../files/transfer.zig").Transfer;
const terminal = @import("../util/password.zig");
const Batch = @import("../codec/crypto.zig").Batch;
const Name = @import("../files/transfer.zig").Name;
const output = @import("../cli/output.zig");

pub fn command(options: zli.InitOptions) !*zli.Command {
    const cmd = try zli.Command.init(options, .{
        .name = "decrypt",
        .description = "Restore one file and keep the encrypted copy",
    }, run);
    try cmd.addPositionalArg(.{ .name = "file", .description = "File to decrypt", .required = true });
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
    try password.read(ctx.io, .once);
    var batch = Batch.init(ctx.allocator, ctx.io, password.bytes[0..password.len]);
    defer batch.deinit();

    var transfer = try Transfer.init(&source);
    defer transfer.deinit();
    var name: Name = undefined;
    const result = transfer.decrypt(&batch, &name) catch |err| switch (err) {
        error.AuthenticationFailed => return error.IncorrectPasswordOrDamagedFile,
        else => return err,
    };
    try transfer.publish(result);
    output.printPath(ctx.writer, path, result) catch return error.OutputExistsButReportingFailed;
}
