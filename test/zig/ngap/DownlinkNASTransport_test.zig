const std = @import("std");
const m = @import("ngap");
const runtime = m.runtime;

test "TestNgapDownlinkNASTransportDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x00, 0x04, 0x40, 0x19, 0x00, 0x00, 0x03, 0x00, 0x0a, 0x00, 0x03, 0x20, 0x90, 0x8a, 0x00, 0x55,
        0x00, 0x02, 0x00, 0x04, 0x00, 0x26, 0x00, 0x05, 0x04, 0x7e, 0x00, 0x5b, 0x01,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
