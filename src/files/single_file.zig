const std = @import("std");
const Source = @import("source.zig").Source;
const files = @import("transfer.zig");
const terminal = @import("../util/password.zig");
const Batch = @import("../codec/crypto.zig").Batch;

pub fn run(io: std.Io, allocator: std.mem.Allocator, path: []const u8, operation: files.Operation, dest: *files.Name) ![]const u8 {
    const signals = terminal.Interrupts.install();
    defer signals.restore();
    const source = try Source.open(.cwd(), io, path);
    defer source.close();
    var password: terminal.Password = .{};
    defer password.clear();
    try password.read(io, operation != .decrypt);
    var batch = Batch.init(allocator, io, password.bytes[0..password.len]);
    defer batch.deinit();
    return files.transfer(&source, &batch, operation, dest);
}
