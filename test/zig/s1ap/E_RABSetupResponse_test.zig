const std = @import("std");
const m = @import("s1ap");
const runtime = m.runtime;

test "TestS1apE_RABSetupResponseDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x20, 0x05, 0x00, 0x23, 0x00, 0x00, 0x03, 0x00, 0x00, 0x40, 0x03, 0x40, 0x2c, 0x12, 0x00, 0x08,
        0x40, 0x02, 0x00, 0x0f, 0x00, 0x1c, 0x40, 0x0f, 0x00, 0x00, 0x27, 0x40, 0x0a, 0x0c, 0x1f, 0x0a,
        0x58, 0x78, 0x52, 0x00, 0x00, 0x0f, 0x06,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.S1AP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
