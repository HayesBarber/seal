const std = @import("std");
const root = @import("commands/root.zig");

pub fn main(init: std.process.Init) !void {
    try root.run(init);
}

test {
    _ = root;
    _ = @import("util/password.zig");
    _ = @import("files/transfer.zig");
    _ = @import("codec/stream.zig");
    _ = @import("codec/crypto.zig");
    _ = @import("codec/format.zig");
}
