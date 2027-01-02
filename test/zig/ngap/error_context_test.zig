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
    try std.testing.expect(diag.present);
    try std.testing.expect(diag.path.len > 0);
    try std.testing.expectEqual(runtime.Encoding.aper, diag.encoding);
    try std.testing.expectEqual(runtime.Direction.decode, diag.direction);
    try std.testing.expectEqual(@as(?runtime.Error, error.BufferUnderflow), diag.code);
    try std.testing.expect(diag.bit_pos > 0);

    var diag2: runtime.Diagnostic = .{};
    try std.testing.expectError(error.ResourceLimit, m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{ .limits = .{ .max_allocated_bytes = 8 } }, &diag2));
    try std.testing.expect(diag2.present);
    try std.testing.expectEqual(@as(?runtime.Error, error.ResourceLimit), diag2.code);

    var diag3: runtime.Diagnostic = .{};
    try std.testing.expectError(error.ResourceLimit, m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{ .limits = .{ .max_depth = 1 } }, &diag3));
    try std.testing.expectEqual(@as(?runtime.Error, error.ResourceLimit), diag3.code);
}

test "ngap encodeInto and reusable arena decode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x00, 0x15, 0x00, 0x33, 0x00, 0x00, 0x04, 0x00, 0x1b, 0x00, 0x09, 0x00, 0x00, 0xf1, 0x10, 0x50,
        0x00, 0x00, 0x00, 0x7c, 0x00, 0x52, 0x40, 0x06, 0x01, 0x80, 0x5a, 0x52, 0x41, 0x4e, 0x00, 0x66,
        0x00, 0x10, 0x00, 0x00, 0x00, 0x31, 0x32, 0x00, 0x00, 0xf1, 0x10, 0x00, 0x00, 0x10, 0x08, 0x00,
        0x00, 0x01, 0x00, 0x15, 0x40, 0x01, 0x20,
    };
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    var diag: runtime.Diagnostic = .{};
    const msg = try m.NGAP_PDU.decodeWithArena(&arena, input, .{ .require_full_input = true }, &diag);
    var buf: [256]u8 = undefined;
    const n = try msg.encodeInto(&buf, .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, buf[0..n]);
    try std.testing.expectError(error.BufferOverflow, msg.encodeInto(buf[0..1], .{}, &diag));

    _ = arena.reset(.retain_capacity);
    const msg2 = try m.NGAP_PDU.decodeWithAllocator(arena.allocator(), input, .{}, &diag);
    try std.testing.expectEqual(@as(i64, 21), msg2.initiating_message.procedure_code);

    var trailing: [input.len + 1]u8 = undefined;
    @memcpy(trailing[0..input.len], input);
    trailing[input.len] = 0;
    try std.testing.expectError(error.TrailingData, m.NGAP_PDU.decodeWithArena(&arena, &trailing, .{ .require_full_input = true }, &diag));
}

test "ngap simple type codec namespace" {
    var val: m.ProtocolIE_ID = 27;
    const bytes = try m.codec.ProtocolIE_ID.encodeAlloc(&val, std.testing.allocator, .{}, null);
    defer std.testing.allocator.free(bytes);
    var decoded = try m.codec.ProtocolIE_ID.decodeOwned(std.testing.allocator, bytes, .{}, null);
    defer decoded.deinit();
    try std.testing.expectEqual(val, decoded.value);
    const buf = try std.testing.allocator.alloc(u8, 8);
    defer std.testing.allocator.free(buf);
    const n = try m.codec.ProtocolIE_ID.encodeInto(&val, buf, .{}, null);
    try std.testing.expectEqualSlices(u8, bytes, buf[0..n]);
}
