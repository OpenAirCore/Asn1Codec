const std = @import("std");
const runtime = @import("zigruntime");
const types = @import("types.zig");
const hex = @import("hex.zig");
const conv_bit_string = @import("conv_bit_string.zig");
const Error = types.Error;

pub const AmfIdBits = struct {
    region_id: runtime.BitString,
    set_id: runtime.BitString,
    ptr_id: runtime.BitString,
};

/// Split a 24-bit AMF ID hex string into Region (8 bits), Set (10 bits) and
/// Pointer (6 bits).
pub fn amfIdToNgap(allocator: std.mem.Allocator, amf_id: []const u8) Error!AmfIdBits {
    if (amf_id.len < 5) return error.InvalidInput;
    const region = try conv_bit_string.hexToBitString(allocator, amf_id[0..2], 8);
    const set = try conv_bit_string.hexToBitString(allocator, amf_id[2..5], 10);
    const tmp = try hex.decodeAlloc(allocator, amf_id[4..]);
    if (tmp.len < 1) return error.InvalidLength;
    const ptr_data = try allocator.alloc(u8, 1);
    var out_byte: u8 = 0;
    var i: usize = 0;
    while (i < 6) : (i += 1) {
        const bit_index = 2 + i;
        const bit = (tmp[bit_index / 8] >> @intCast(7 - (bit_index % 8))) & 1;
        if (bit != 0) out_byte |= (@as(u8, 1) << @intCast(7 - i));
    }
    ptr_data[0] = out_byte;
    return .{
        .region_id = region,
        .set_id = set,
        .ptr_id = .{ .data = ptr_data, .bit_len = 6 },
    };
}

/// Join Region/Set/Pointer bit strings back into a 6-character AMF ID hex
/// string (Region 2 chars + Set 3 chars + Pointer 1 char).
pub fn amfIdToModels(allocator: std.mem.Allocator, region_id: runtime.BitString, set_id: runtime.BitString, ptr_id: runtime.BitString) Error![]u8 {
    if (region_id.data.len < 1 or set_id.data.len < 2 or ptr_id.data.len < 1) return error.InvalidLength;
    const region_hex = try conv_bit_string.bitStringToHex(allocator, region_id);
    const tmp = [2]u8{
        set_id.data[0],
        (set_id.data[1] & 0xc0) | (ptr_id.data[0] >> 2),
    };
    const out = try allocator.alloc(u8, region_hex.len + 4);
    @memcpy(out[0..region_hex.len], region_hex);
    out[region_hex.len] = hex.nibbleToChar(@intCast(tmp[0] >> 4));
    out[region_hex.len + 1] = hex.nibbleToChar(@intCast(tmp[0] & 0x0f));
    out[region_hex.len + 2] = hex.nibbleToChar(@intCast(tmp[1] >> 4));
    out[region_hex.len + 3] = hex.nibbleToChar(@intCast(tmp[1] & 0x0f));
    return out;
}
