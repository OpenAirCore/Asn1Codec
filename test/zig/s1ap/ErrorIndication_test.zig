const std = @import("std");
const m = @import("s1ap");
const runtime = m.runtime;

test "TestS1apErrorIndicationDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x00, 0x0f, 0x40, 0x0f, 0x00, 0x00, 0x02, 0x00, 0x08, 0x40, 0x02, 0x00, 0x01, 0x00, 0x02, 0x40,
        0x02, 0x01, 0xc0,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.S1AP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
