const std = @import("std");
const Error = @import("types.zig").Error;

pub fn getBit(data: []const u8, bit_index: usize) u1 {
    const byte_idx = bit_index / 8;
    if (byte_idx >= data.len) return 0;
    const shift: u3 = @intCast(7 - (bit_index % 8));
    return @intCast((data[byte_idx] >> shift) & 1);
}

pub fn setBit(data: []u8, bit_index: usize, bit: u1) void {
    const byte_idx = bit_index / 8;
    if (byte_idx >= data.len) return;
    if (bit != 0) {
        const shift: u3 = @intCast(7 - (bit_index % 8));
        data[byte_idx] |= (@as(u8, 1) << shift);
    }
}

pub fn bitLenU64(x: u64) usize {
    if (x == 0) return 0;
    return 64 - @clz(x);
}

pub fn byteLenForValue(x: u64) usize {
    if (x == 0) return 1;
    return (bitLenU64(x) + 7) / 8;
}

pub fn nextFragmentLen(remaining: usize) usize {
    const fragment: usize = 16384;
    if (remaining < fragment) return remaining;
    var n = remaining / fragment;
    if (n > 4) n = 4;
    return n * fragment;
}

pub fn toUsize(v: i64) Error!usize {
    if (v < 0) return error.ConstraintViolation;
    return std.math.cast(usize, v) orelse error.ConstraintViolation;
}

pub fn toI64(v: usize) Error!i64 {
    return std.math.cast(i64, v) orelse error.ConstraintViolation;
}

pub fn twoComplementBytes(value: i64, buf: *[8]u8) []const u8 {
    const u: u64 = @bitCast(value);
    var i: usize = 0;
    while (i < 8) : (i += 1) {
        buf[i] = @intCast((u >> @intCast((7 - i) * 8)) & 0xff);
    }
    var start: usize = 0;
    if (value >= 0) {
        while (start < 7 and buf[start] == 0x00 and (buf[start + 1] & 0x80) == 0) start += 1;
    } else {
        while (start < 7 and buf[start] == 0xFF and (buf[start + 1] & 0x80) == 0x80) start += 1;
    }
    return buf[start..];
}

pub fn decodeTwoComplement(data: []const u8) Error!i64 {
    if (data.len == 0 or data.len > 8) return error.ConstraintViolation;
    var u: u64 = 0;
    for (data) |bt| {
        u = (u << 8) | bt;
    }
    if ((data[0] & 0x80) != 0) {
        const shift: u6 = @intCast(data.len * 8);
        if (shift < 64) u |= (~@as(u64, 0)) << shift;
    }
    return @bitCast(u);
}

pub fn typeNameFromPath(path: []const u8) []const u8 {
    if (std.mem.indexOfScalar(u8, path, '.')) |idx| return path[0..idx];
    return path;
}
