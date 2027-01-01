const std = @import("std");
const m = @import("ngap");
const runtime = m.runtime;

test "TestNgapDownlinkRANStatusTransferDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x00, 0x07, 0x40, 0x1f, 0x00, 0x00, 0x03, 0x00, 0x0a, 0x00, 0x04, 0x40, 0x04, 0xb8, 0x78, 0x00,
        0x55, 0x00, 0x02, 0x00, 0x7c, 0x00, 0x54, 0x00, 0x0a, 0x00, 0x00, 0x80, 0x2d, 0x00, 0x00, 0x40,
        0x00, 0x00, 0x00,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
