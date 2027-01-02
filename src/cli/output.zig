const std = @import("std");

pub fn printPath(writer: *std.Io.Writer, path: []const u8, name: []const u8) !void {
    try writer.print("{s}{s}\n", .{ path[0 .. path.len - std.fs.path.basename(path).len], name });
    try writer.flush();
}

test "print the sibling path" {
    var buf: [128]u8 = undefined;
    var writer = std.Io.Writer.fixed(&buf);
    try printPath(&writer, "docs/a.txt", "docs.txt.seal");
    try std.testing.expectEqualStrings("docs/docs.txt.seal\n", writer.buffered());
}
