const std = @import("std");
const m = @import("ngap");
const runtime = m.runtime;

test "TestNgapUEContextReleaseCommandDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x00, 0x29, 0x00, 0x12, 0x00, 0x00, 0x02, 0x00, 0x72, 0x00, 0x05, 0x02, 0x90, 0x89, 0x00, 0x03,
        0x00, 0x0f, 0x40, 0x02, 0x00, 0x00,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
