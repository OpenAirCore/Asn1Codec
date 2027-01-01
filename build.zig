const std = @import("std");

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{});
    const optimize = b.standardOptimizeOption(.{});

    const runtime_mod = b.addModule("zigruntime", .{
        .root_source_file = b.path("runtime/zigruntime/root.zig"),
        .target = target,
        .optimize = optimize,
    });

    const ngap_mod = b.addModule("ngap", .{
        .root_source_file = b.path("gen/zig/ngap/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "zigruntime", .module = runtime_mod }},
    });
    const s1ap_mod = b.addModule("s1ap", .{
        .root_source_file = b.path("gen/zig/s1ap/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "zigruntime", .module = runtime_mod }},
    });
    const rrc_5g_mod = b.addModule("rrc_5g", .{
        .root_source_file = b.path("gen/zig/rrc_5g/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "zigruntime", .module = runtime_mod }},
    });
    const rrc_4g_mod = b.addModule("rrc_4g", .{
        .root_source_file = b.path("gen/zig/rrc_4g/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "zigruntime", .module = runtime_mod }},
    });

    const f1ap_mod = b.addModule("f1ap", .{
        .root_source_file = b.path("gen/zig/f1ap/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "zigruntime", .module = runtime_mod }},
    });

    const xnap_mod = b.addModule("xnap", .{
        .root_source_file = b.path("gen/zig/xnap/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "zigruntime", .module = runtime_mod }},
    });

    const e1ap_mod = b.addModule("e1ap", .{
        .root_source_file = b.path("gen/zig/e1ap/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "zigruntime", .module = runtime_mod }},
    });

    const lpp_mod = b.addModule("lpp", .{
        .root_source_file = b.path("gen/zig/lpp/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "zigruntime", .module = runtime_mod }},
    });

    const nrppa_mod = b.addModule("nrppa", .{
        .root_source_file = b.path("gen/zig/nrppa/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{.{ .name = "zigruntime", .module = runtime_mod }},
    });

    const ngap_utils_mod = b.addModule("ngap_utils", .{
        .root_source_file = b.path("utils/zig/ngap_utils/root.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &.{
            .{ .name = "zigruntime", .module = runtime_mod },
            .{ .name = "ngap", .module = ngap_mod },
        },
    });

    const test_step = b.step("test", "Run Zig runtime, codec and utility tests");

    // Runtime unit tests.
    const runtime_tests = b.addTest(.{
        .root_module = b.createModule(.{
            .root_source_file = b.path("runtime/zigruntime/root.zig"),
            .target = target,
            .optimize = optimize,
        }),
    });
    test_step.dependOn(&b.addRunArtifact(runtime_tests).step);

    const tests = [_]struct {
        name: []const u8,
        mod: *std.Build.Module,
        test_file: []const u8,
    }{
        .{ .name = "ngap", .mod = ngap_mod, .test_file = "test/zig/ngap/all_test.zig" },
        .{ .name = "s1ap", .mod = s1ap_mod, .test_file = "test/zig/s1ap/all_test.zig" },
        .{ .name = "rrc_5g", .mod = rrc_5g_mod, .test_file = "test/zig/rrc_5g/all_test.zig" },
        .{ .name = "rrc_4g", .mod = rrc_4g_mod, .test_file = "test/zig/rrc_4g/all_test.zig" },
        .{ .name = "f1ap", .mod = f1ap_mod, .test_file = "test/zig/f1ap/all_test.zig" },
        .{ .name = "xnap", .mod = xnap_mod, .test_file = "test/zig/xnap/all_test.zig" },
        .{ .name = "e1ap", .mod = e1ap_mod, .test_file = "test/zig/e1ap/all_test.zig" },
        .{ .name = "lpp", .mod = lpp_mod, .test_file = "test/zig/lpp/all_test.zig" },
        .{ .name = "nrppa", .mod = nrppa_mod, .test_file = "test/zig/nrppa/all_test.zig" },
    };
    inline for (tests) |p| {
        const test_mod = b.createModule(.{
            .root_source_file = b.path(p.test_file),
            .target = target,
            .optimize = optimize,
            .imports = &.{.{ .name = p.name, .module = p.mod }},
        });
        const test_artifact = b.addTest(.{ .root_module = test_mod });
        test_step.dependOn(&b.addRunArtifact(test_artifact).step);
    }

    const ngap_utils_tests = b.addTest(.{
        .root_module = b.createModule(.{
            .root_source_file = b.path("test/zig/ngap_utils_test.zig"),
            .target = target,
            .optimize = optimize,
            .imports = &.{
                .{ .name = "ngap_utils", .module = ngap_utils_mod },
                .{ .name = "ngap", .module = ngap_mod },
                .{ .name = "zigruntime", .module = runtime_mod },
            },
        }),
    });
    test_step.dependOn(&b.addRunArtifact(ngap_utils_tests).step);

    // Full declaration compilation check for all generated packages.
    const check_step = b.step("check-all", "Compile every generated declaration");
    const all_mod_imports = [_]std.Build.Module.Import{
        .{ .name = "ngap", .module = ngap_mod },
        .{ .name = "s1ap", .module = s1ap_mod },
        .{ .name = "rrc_5g", .module = rrc_5g_mod },
        .{ .name = "rrc_4g", .module = rrc_4g_mod },
        .{ .name = "f1ap", .module = f1ap_mod },
        .{ .name = "xnap", .module = xnap_mod },
        .{ .name = "e1ap", .module = e1ap_mod },
        .{ .name = "lpp", .module = lpp_mod },
        .{ .name = "nrppa", .module = nrppa_mod },
    };
    const check_mod = b.createModule(.{
        .root_source_file = b.path("test/zig/compile_all_test.zig"),
        .target = target,
        .optimize = optimize,
        .imports = &all_mod_imports,
    });
    const check_tests = b.addTest(.{ .root_module = check_mod });
    check_step.dependOn(&b.addRunArtifact(check_tests).step);
}
