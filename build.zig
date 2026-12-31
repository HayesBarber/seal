const std = @import("std");

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{});
    const optimize = b.standardOptimizeOption(.{});
    const zli = b.dependency("zli", .{ .target = target, .optimize = optimize });
    const root = b.createModule(.{
        .root_source_file = b.path("src/main.zig"),
        .target = target,
        .optimize = optimize,
    });
    root.addImport("zli", zli.module("zli"));
    b.installArtifact(b.addExecutable(.{ .name = "seal", .root_module = root }));
    const tests = b.addTest(.{ .root_module = root });
    b.step("test", "Run Seal tests").dependOn(&b.addRunArtifact(tests).step);
}
