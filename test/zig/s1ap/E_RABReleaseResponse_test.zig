const std = @import("std");
const m = @import("s1ap");
const runtime = m.runtime;

test "TestS1apE_RABReleaseResponseDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x20, 0x07, 0x00, 0x1a, 0x00, 0x00, 0x03, 0x00, 0x00, 0x40, 0x03, 0x40, 0x2e, 0xe1, 0x00, 0x08,
        0x40, 0x02, 0x00, 0x00, 0x00, 0x45, 0x40, 0x06, 0x00, 0x00, 0x0f, 0x40, 0x01, 0x0e,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.S1AP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
