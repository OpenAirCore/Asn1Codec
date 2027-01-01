const std = @import("std");
const m = @import("s1ap");
const runtime = m.runtime;

test "TestS1apS1SetupResponseDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x20, 0x11, 0x00, 0x20, 0x00, 0x00, 0x03, 0x00, 0x3d, 0x40, 0x05, 0x01, 0x00, 0x6d, 0x6d, 0x65,
        0x00, 0x69, 0x00, 0x0b, 0x00, 0x00, 0x64, 0xf0, 0x11, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00,
        0x57, 0x40, 0x01, 0xff,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.S1AP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
