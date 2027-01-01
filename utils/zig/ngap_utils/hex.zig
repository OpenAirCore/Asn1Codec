const std = @import("std");
const types = @import("types.zig");
const Error = types.Error;

pub fn nibbleToChar(n: u4) u8 {
    return if (n < 10) '0' + @as(u8, n) else 'a' + (@as(u8, n) - 10);
}

pub fn charToNibble(c: u8) ?u4 {
    return switch (c) {
        '0'...'9' => @intCast(c - '0'),
        'a'...'f' => @intCast(c - 'a' + 10),
        'A'...'F' => @intCast(c - 'A' + 10),
        else => null,
    };
}

pub fn decodeAlloc(allocator: std.mem.Allocator, input: []const u8) Error![]u8 {
    if (input.len % 2 != 0) return error.InvalidHex;
    const out = try allocator.alloc(u8, input.len / 2);
    var i: usize = 0;
    while (i < out.len) : (i += 1) {
        const hi = charToNibble(input[i * 2]) orelse return error.InvalidHex;
        const lo = charToNibble(input[i * 2 + 1]) orelse return error.InvalidHex;
        out[i] = (@as(u8, hi) << 4) | @as(u8, lo);
    }
    return out;
}

pub fn encodeAlloc(allocator: std.mem.Allocator, input: []const u8) Error![]u8 {
    const out = try allocator.alloc(u8, input.len * 2);
    for (input, 0..) |b, i| {
        out[i * 2] = nibbleToChar(@intCast(b >> 4));
        out[i * 2 + 1] = nibbleToChar(@intCast(b & 0x0f));
    }
    return out;
}
