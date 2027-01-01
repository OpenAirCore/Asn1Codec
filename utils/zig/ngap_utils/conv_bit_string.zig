const std = @import("std");
const runtime = @import("zigruntime");
const types = @import("types.zig");
const hex = @import("hex.zig");
const Error = types.Error;

/// Convert a BIT STRING to a lowercase hex string, keeping only the characters
/// that correspond to valid bits (padding bits are excluded).
pub fn bitStringToHex(allocator: std.mem.Allocator, bit_string: runtime.BitString) Error![]u8 {
    const hex_len = (bit_string.bit_len + 3) / 4;
    if (hex_len > bit_string.data.len * 2) return error.InvalidLength;
    const out = try allocator.alloc(u8, hex_len);
    var i: usize = 0;
    while (i < hex_len) : (i += 1) {
        const byte = bit_string.data[i / 2];
        const nibble: u4 = if (i % 2 == 0)
            @intCast(byte >> 4)
        else
            @intCast(byte & 0x0f);
        out[i] = hex.nibbleToChar(nibble);
    }
    return out;
}

/// Convert a GNB ID BIT STRING to the display hex string used by NGAP
/// tooling: right-align the value after removing byte padding bits.
pub fn gnbIdBitStringToHex(allocator: std.mem.Allocator, bit_string: runtime.BitString) Error![]u8 {
    const hex_len = (bit_string.bit_len + 3) / 4;
    if (hex_len > 16) return error.InvalidLength;
    const pad_len: u6 = @intCast((8 - (bit_string.bit_len % 8)) % 8);
    var num: u64 = 0;
    for (bit_string.data) |b| {
        num = (num << 8) | @as(u64, b);
    }
    num >>= pad_len;
    var digits: [16]u8 = undefined;
    var i: usize = 16;
    while (i > 0) {
        i -= 1;
        digits[i] = hex.nibbleToChar(@intCast(num & 0x0f));
        num >>= 4;
    }
    const out = try allocator.alloc(u8, hex_len);
    @memcpy(out, digits[16 - hex_len ..]);
    return out;
}

/// Parse a hex string into a BIT STRING left-aligned on byte boundaries.
pub fn hexToBitString(allocator: std.mem.Allocator, hex_string: []const u8, bit_length: usize) Error!runtime.BitString {
    const hex_len = (bit_length + 3) / 4;
    if (hex_string.len != hex_len) return error.InvalidLength;
    const data_len = (bit_length + 7) / 8;
    if (data_len == 0) return .{};
    const data = try allocator.alloc(u8, data_len);
    @memset(data, 0);
    var i: usize = 0;
    while (i < hex_len) : (i += 1) {
        const nibble = hex.charToNibble(hex_string[i]) orelse return error.InvalidHex;
        const byte_idx = i / 2;
        if (i % 2 == 0) {
            data[byte_idx] |= @as(u8, nibble) << 4;
        } else {
            data[byte_idx] |= @as(u8, nibble);
        }
    }
    const rem = bit_length % 8;
    if (rem != 0) {
        const shift: u3 = @intCast(8 - rem);
        data[data.len - 1] &= (@as(u8, 0xff) << shift);
    }
    return .{ .data = data, .bit_len = bit_length };
}

/// Wrap a byte array as a BIT STRING of the requested bit length without
/// allocating; the returned value borrows `byte_array`.
pub fn byteToBitString(byte_array: []const u8, bit_length: usize) Error!runtime.BitString {
    const byte_len = (bit_length + 7) / 8;
    if (byte_len > byte_array.len) return error.InvalidLength;
    if (bit_length == 0) return .{};
    return .{ .data = byte_array[0..byte_len], .bit_len = bit_length };
}
