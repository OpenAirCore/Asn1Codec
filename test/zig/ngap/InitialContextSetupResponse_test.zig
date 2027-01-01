const std = @import("std");
const m = @import("ngap");
const runtime = m.runtime;

test "TestNgapInitialContextSetupResponseDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x20, 0x0e, 0x00, 0x26, 0x00, 0x00, 0x03, 0x00, 0x0a, 0x40, 0x03, 0x20, 0x71, 0x92, 0x00, 0x55,
        0x40, 0x03, 0x40, 0x01, 0xc5, 0x00, 0x48, 0x40, 0x11, 0x00, 0x00, 0x01, 0x0d, 0x00, 0x03, 0xe0,
        0xc0, 0xa8, 0x58, 0x68, 0x00, 0x00, 0x01, 0xcf, 0x00, 0x01,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
