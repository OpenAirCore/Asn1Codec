const std = @import("std");
const ngap = @import("ngap");
const types = @import("types.zig");
const Error = types.Error;

/// Decode a 2-byte big-endian NGAP PortNumber.
pub fn portNumberToInt(port: []const u8) Error!u16 {
    if (port.len != 2) return error.InvalidLength;
    return (@as(u16, port[0]) << 8) | @as(u16, port[1]);
}

/// Encode a port as a 2-byte big-endian NGAP PortNumber.
pub fn portNumberToNgap(allocator: std.mem.Allocator, port: u16) Error!ngap.PortNumber {
    const out = try allocator.alloc(u8, 2);
    out[0] = @intCast(port >> 8);
    out[1] = @intCast(port & 0xff);
    return out;
}
