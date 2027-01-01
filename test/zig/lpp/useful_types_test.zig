const std = @import("std");
const m = @import("lpp");
const runtime = m.runtime;

test "lpp useful types roundtrip" {
    @setEvalBranchQuota(1000000);
    var arena_state = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena_state.deinit();
    const arena = arena_state.allocator();

    var utc = m.UTC_Time_r15{ .utc_time_r15 = @constCast("250101000000Z"), .utc_time_ms_r15 = 123 };
    var diag: runtime.Diagnostic = .{};
    const encoded = try utc.encodeAlloc(arena, .{}, &diag);
    var decoded = try m.UTC_Time_r15.decodeOwned(std.testing.allocator, encoded, .{}, &diag);
    defer decoded.deinit();
    try std.testing.expectEqualStrings("250101000000Z", decoded.value.utc_time_r15);
    try std.testing.expectEqual(@as(i64, 123), decoded.value.utc_time_ms_r15);

    var antenna = m.AntennaDescription_r15{ .antenna_descriptor_r15 = @constCast("antenna-1") };
    const encoded2 = try antenna.encodeAlloc(arena, .{}, &diag);
    var decoded2 = try m.AntennaDescription_r15.decodeOwned(std.testing.allocator, encoded2, .{}, &diag);
    defer decoded2.deinit();
    try std.testing.expectEqualStrings("antenna-1", decoded2.value.antenna_descriptor_r15);
}
