const std = @import("std");
const ngap = @import("ngap");
const models = @import("models.zig");
const types = @import("types.zig");
const hex = @import("hex.zig");
const Error = types.Error;

/// Encode a PLMN ID (3 decimal MCC digits + 2/3 decimal MNC digits) as the
/// 3-byte NGAP PLMNIdentity BCD representation.
pub fn plmnIdToNgap(allocator: std.mem.Allocator, plmn: models.PlmnId) Error!ngap.PLMNIdentity {
    if (plmn.mcc.len != 3) return error.InvalidInput;
    if (plmn.mnc.len != 2 and plmn.mnc.len != 3) return error.InvalidInput;

    var chars: [6]u8 = undefined;
    chars[0] = plmn.mcc[1];
    chars[1] = plmn.mcc[0];
    if (plmn.mnc.len == 2) {
        chars[2] = 'f';
        chars[3] = plmn.mcc[2];
        chars[4] = plmn.mnc[1];
        chars[5] = plmn.mnc[0];
    } else {
        chars[2] = plmn.mnc[0];
        chars[3] = plmn.mcc[2];
        chars[4] = plmn.mnc[2];
        chars[5] = plmn.mnc[1];
    }
    const out = try allocator.alloc(u8, 3);
    var i: usize = 0;
    while (i < 3) : (i += 1) {
        const hi = hex.charToNibble(chars[i * 2]) orelse return error.InvalidHex;
        const lo = hex.charToNibble(chars[i * 2 + 1]) orelse return error.InvalidHex;
        out[i] = (@as(u8, hi) << 4) | @as(u8, lo);
    }
    return out;
}

/// Decode a 3-byte NGAP PLMNIdentity BCD representation into MCC/MNC strings.
pub fn plmnIdToModels(allocator: std.mem.Allocator, plmn: []const u8) Error!models.PlmnId {
    if (plmn.len != 3) return error.InvalidLength;
    var encoded: [6]u8 = undefined;
    encoded[0] = hex.nibbleToChar(@intCast(plmn[0] >> 4));
    encoded[1] = hex.nibbleToChar(@intCast(plmn[0] & 0x0f));
    encoded[2] = hex.nibbleToChar(@intCast(plmn[1] >> 4));
    encoded[3] = hex.nibbleToChar(@intCast(plmn[1] & 0x0f));
    encoded[4] = hex.nibbleToChar(@intCast(plmn[2] >> 4));
    encoded[5] = hex.nibbleToChar(@intCast(plmn[2] & 0x0f));

    const mcc = try allocator.alloc(u8, 3);
    mcc[0] = encoded[1];
    mcc[1] = encoded[0];
    mcc[2] = encoded[3];

    const three_digit_mnc = encoded[2] != 'f';
    const mnc_len: usize = if (three_digit_mnc) 3 else 2;
    const mnc = try allocator.alloc(u8, mnc_len);
    if (three_digit_mnc) {
        mnc[0] = encoded[2];
        mnc[1] = encoded[5];
        mnc[2] = encoded[4];
    } else {
        mnc[0] = encoded[5];
        mnc[1] = encoded[4];
    }
    return .{ .mcc = mcc, .mnc = mnc };
}
