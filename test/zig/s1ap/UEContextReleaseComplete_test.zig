const std = @import("std");
const m = @import("s1ap");
const runtime = m.runtime;

test "TestS1apUEContextReleaseCompleteDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x20, 0x17, 0x00, 0x10, 0x00, 0x00, 0x02, 0x00, 0x00, 0x40, 0x03, 0x40, 0x2c, 0x0e, 0x00, 0x08,
        0x40, 0x02, 0x00, 0x06,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.S1AP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
