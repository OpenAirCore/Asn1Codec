const std = @import("std");
const m = @import("ngap");
const runtime = m.runtime;

test "TestNgapNGSetupRequestDecodeEncode" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x00, 0x15, 0x00, 0x33, 0x00, 0x00, 0x04, 0x00, 0x1b, 0x00, 0x09, 0x00, 0x00, 0xf1, 0x10, 0x50,
        0x00, 0x00, 0x00, 0x7c, 0x00, 0x52, 0x40, 0x06, 0x01, 0x80, 0x5a, 0x52, 0x41, 0x4e, 0x00, 0x66,
        0x00, 0x10, 0x00, 0x00, 0x00, 0x31, 0x32, 0x00, 0x00, 0xf1, 0x10, 0x00, 0x00, 0x10, 0x08, 0x00,
        0x00, 0x01, 0x00, 0x15, 0x40, 0x01, 0x20,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const out = try decoded.value.encodeAlloc(arena.allocator(), .{}, &diag);
    try std.testing.expectEqualSlices(u8, input, out);
}

test "ngap NGSetupRequest field assertions and Validate" {
    @setEvalBranchQuota(1000000);
    const input = &[_]u8{
        0x00, 0x15, 0x00, 0x33, 0x00, 0x00, 0x04, 0x00, 0x1b, 0x00, 0x09, 0x00, 0x00, 0xf1, 0x10, 0x50,
        0x00, 0x00, 0x00, 0x7c, 0x00, 0x52, 0x40, 0x06, 0x01, 0x80, 0x5a, 0x52, 0x41, 0x4e, 0x00, 0x66,
        0x00, 0x10, 0x00, 0x00, 0x00, 0x31, 0x32, 0x00, 0x00, 0xf1, 0x10, 0x00, 0x00, 0x10, 0x08, 0x00,
        0x00, 0x01, 0x00, 0x15, 0x40, 0x01, 0x20,
    };
    var diag: runtime.Diagnostic = .{};
    var decoded = try m.NGAP_PDU.decodeOwned(std.testing.allocator, input, .{}, &diag);
    defer decoded.deinit();
    switch (decoded.value) {
        .initiating_message => |im| {
            try std.testing.expectEqual(@as(i64, 21), im.procedure_code);
            try std.testing.expectEqual(m.CriticalityReject, im.criticality);
            switch (im.value) {
                .ng_setup_request => |req| {
                    try std.testing.expectEqual(@as(usize, 4), req.protocol_i_es.len);
                    try std.testing.expectEqual(@as(i64, 27), req.protocol_i_es[0].id);
                    try std.testing.expectEqual(@as(i64, 82), req.protocol_i_es[1].id);
                    try std.testing.expectEqual(@as(i64, 102), req.protocol_i_es[2].id);
                    try std.testing.expectEqual(@as(i64, 21), req.protocol_i_es[3].id);
                    try req.validate();
                },
                else => return error.TestUnexpectedResult,
            }
        },
        else => return error.TestUnexpectedResult,
    }
}
