const std = @import("std");
const ngap = @import("ngap");
const models = @import("models.zig");
const types = @import("types.zig");
const hex = @import("hex.zig");
const conv_plmn_id = @import("conv_plmn_id.zig");
const Error = types.Error;

/// Encode a model Tai as NGAP TAI.
pub fn taiToNgap(allocator: std.mem.Allocator, tai: models.Tai) Error!ngap.TAI {
    var result: ngap.TAI = .{};
    if (tai.plmn_id) |plmn| {
        result.plmn_identity = try conv_plmn_id.plmnIdToNgap(allocator, plmn);
    }
    if (tai.tac.len > 0) {
        result.tac = try hex.decodeAlloc(allocator, tai.tac);
    }
    return result;
}

/// Decode NGAP TAI into a model Tai.
pub fn taiToModels(allocator: std.mem.Allocator, tai: ngap.TAI) Error!models.Tai {
    const plmn = try conv_plmn_id.plmnIdToModels(allocator, tai.plmn_identity);
    const tac = try hex.encodeAlloc(allocator, tai.tac);
    return .{ .plmn_id = plmn, .tac = tac };
}
