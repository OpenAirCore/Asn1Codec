const std = @import("std");
const m = @import("ngap");
const runtime = m.runtime;

test "TestNgapHandoverNotifyDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x00, 0x0b, 0x40, 0x24, 0x00, 0x00, 0x03, 0x00, 0x0a, 0x00, 0x03, 0x20, 0x71, 0x90, 0x00, 0x55,
        0x00, 0x03, 0x40, 0x01, 0x6a, 0x00, 0x79, 0x40, 0x0f, 0x40, 0x64, 0xf0, 0x02, 0x00, 0x01, 0xb0,
        0x00, 0x10, 0x64, 0xf0, 0x02, 0x00, 0x00, 0x52,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
