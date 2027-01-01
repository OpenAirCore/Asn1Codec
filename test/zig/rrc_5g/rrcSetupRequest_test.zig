const std = @import("std");
const m = @import("rrc_5g");
const runtime = m.runtime;

test "TestRrcSetupRequestDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x1c, 0x5a, 0x63, 0x02, 0xd2, 0xc6,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.UL_CCCH_Message.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
