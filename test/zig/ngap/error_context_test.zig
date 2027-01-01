const std = @import("std");
const m = @import("ngap");
const runtime = m.runtime;

test "ngap diagnostics and decode limits" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x00, 0x15, 0x00, 0x33, 0x00, 0x00, 0x04, 0x00, 0x1b, 0x00, 0x09, 0x00, 0x00, 0xf1, 0x10, 0x50,
        0x00, 0x00, 0x00, 0x7c, 0x00, 0x52, 0x40, 0x06, 0x01, 0x80, 0x5a, 0x52, 0x41, 0x4e, 0x00, 0x66,
        0x00, 0x10, 0x00, 0x00, 0x00, 0x31, 0x32, 0x00, 0x00, 0xf1, 0x10, 0x00, 0x00, 0x10, 0x08, 0x00,
        0x00, 0x01, 0x00, 0x15, 0x40, 0x01, 0x20,
    };
    var diag: runtime.Diagnostic = .{};
    try std.testing.expectError(error.BufferUnderflow, m.NGAP_PDU.decodeOwned(std.testing.allocator, input[0 .. input.len - 4], .{}, &diag));
    try std.testing.expect(diag.captured);
    try std.testing.expect(diag.path.len > 0);
    try std.testing.expectEqual(runtime.Encoding.aper, diag.encoding);
    try std.testing.expectEqual(runtime.Direction.decode, diag.direction);
    try std.testing.expectEqual(@as(?runtime.Error, error.BufferUnderflow), diag.code);
    try std.testing.expect(diag.bit_pos > 0);

    var diag2: runtime.Diagnostic = .{};
    try std.testing.expectError(error.ResourceLimit, m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{ .limits = .{ .max_allocated_bytes = 8 } }, &diag2));
    try std.testing.expect(diag2.captured);
    try std.testing.expectEqual(@as(?runtime.Error, error.ResourceLimit), diag2.code);

    var diag3: runtime.Diagnostic = .{};
    try std.testing.expectError(error.ResourceLimit, m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{ .limits = .{ .max_depth = 1 } }, &diag3));
    try std.testing.expectEqual(@as(?runtime.Error, error.ResourceLimit), diag3.code);
}
