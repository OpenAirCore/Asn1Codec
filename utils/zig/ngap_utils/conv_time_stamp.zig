const std = @import("std");
const ngap = @import("ngap");
const types = @import("types.zig");
const Error = types.Error;

/// Decode a 4-byte big-endian NGAP TimeStamp as signed int32, matching the
/// Go utility's bit-preserving conversion.
pub fn timeStampToInt32(time_stamp: []const u8) Error!i32 {
    if (time_stamp.len != 4) return error.InvalidLength;
    const u: u32 = (@as(u32, time_stamp[0]) << 24) |
        (@as(u32, time_stamp[1]) << 16) |
        (@as(u32, time_stamp[2]) << 8) |
        @as(u32, time_stamp[3]);
    return @bitCast(u);
}

/// Encode a signed int32 timestamp as a 4-byte big-endian NGAP TimeStamp.
pub fn timeStampToNgap(allocator: std.mem.Allocator, time_stamp: i32) Error!ngap.TimeStamp {
    const u: u32 = @bitCast(time_stamp);
    const out = try allocator.alloc(u8, 4);
    out[0] = @intCast((u >> 24) & 0xff);
    out[1] = @intCast((u >> 16) & 0xff);
    out[2] = @intCast((u >> 8) & 0xff);
    out[3] = @intCast(u & 0xff);
    return out;
}
