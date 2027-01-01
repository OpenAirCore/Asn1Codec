const std = @import("std");
const m = @import("nrppa");
const runtime = m.runtime;

test "TestNrppaErrorIndicationDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{ 0x00, 0x00, 0x40, 0x00, 0x05, 0x38, 0x00, 0x01, 0x00, 0x00, 0x40, 0x01, 0x80 };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.NRPPA_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}
