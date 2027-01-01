const std = @import("std");
const m = @import("rrc_5g");
const runtime = m.runtime;

test "TestRrcReconfigurationCompleteDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x08, 0x00,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.UL_DCCH_Message.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
