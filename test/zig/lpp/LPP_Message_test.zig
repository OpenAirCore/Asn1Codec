const std = @import("std");
const m = @import("lpp");
const runtime = m.runtime;

test "TestLppMessageDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{ 0xc0, 0x0f, 0x03 };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.LPP_Message.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
