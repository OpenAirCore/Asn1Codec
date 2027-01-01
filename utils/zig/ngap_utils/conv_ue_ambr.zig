const std = @import("std");
const types = @import("types.zig");
const Error = types.Error;

/// Convert a UE-AMBR string such as "100 Mbps" into bits per second.
pub fn ueAmbrToInt64(model_ambr: []const u8) Error!i64 {
    var it = std.mem.splitScalar(u8, model_ambr, ' ');
    const number_text = it.next() orelse return error.InvalidInput;
    const unit = it.next() orelse return error.InvalidInput;
    if (it.next() != null) return error.InvalidInput;

    const value = std.fmt.parseFloat(f64, number_text) catch return error.InvalidInput;
    const multiplier: f64 = if (std.mem.eql(u8, unit, "bps"))
        1.0
    else if (std.mem.eql(u8, unit, "Kbps"))
        1000.0
    else if (std.mem.eql(u8, unit, "Mbps"))
        1_000_000.0
    else if (std.mem.eql(u8, unit, "Gbps"))
        1_000_000_000.0
    else if (std.mem.eql(u8, unit, "Tbps"))
        1_000_000_000_000.0
    else
        1.0;
    const scaled = value * multiplier;
    if (!std.math.isFinite(scaled)) return error.InvalidInput;
    if (scaled < -9.223372036854775e18 or scaled >= 9.223372036854775e18) return error.InvalidInput;
    return @intFromFloat(scaled);
}
