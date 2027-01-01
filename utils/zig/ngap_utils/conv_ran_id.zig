const std = @import("std");
const runtime = @import("zigruntime");
const ngap = @import("ngap");
const models = @import("models.zig");
const types = @import("types.zig");
const conv_plmn_id = @import("conv_plmn_id.zig");
const conv_bit_string = @import("conv_bit_string.zig");
const Error = types.Error;

fn prefixHex(allocator: std.mem.Allocator, prefix: []const u8, bs: runtime.BitString) Error![]const u8 {
    const hex = try conv_bit_string.bitStringToHex(allocator, bs);
    const out = try allocator.alloc(u8, prefix.len + hex.len);
    @memcpy(out[0..prefix.len], prefix);
    @memcpy(out[prefix.len..], hex);
    return out;
}

/// Convert NGAP GlobalRANNodeID into the model GlobalRanNodeId.
pub fn ranIdToModels(allocator: std.mem.Allocator, ran_node_id: ngap.GlobalRANNodeID) Error!models.GlobalRanNodeId {
    var result: models.GlobalRanNodeId = .{};
    switch (ran_node_id) {
        .global_gnb_id => |gnb| {
            result.plmn_id = try conv_plmn_id.plmnIdToModels(allocator, gnb.plmn_identity);
            switch (gnb.gnb_id) {
                .gnb_id => |bs| {
                    result.gnb_id = .{
                        .bit_length = @intCast(bs.bit_len),
                        .gnb_value = try conv_bit_string.gnbIdBitStringToHex(allocator, bs),
                    };
                },
                else => {},
            }
        },
        .global_ng_enb_id => |ng_enb| {
            result.plmn_id = try conv_plmn_id.plmnIdToModels(allocator, ng_enb.plmn_identity);
            switch (ng_enb.ng_enb_id) {
                .macro_ng_enb_id => |bs| {
                    result.nge_nb_id = try prefixHex(allocator, "MacroNGeNB-", bs);
                },
                .short_macro_ng_enb_id => |bs| {
                    result.nge_nb_id = try prefixHex(allocator, "SMacroNGeNB-", bs);
                },
                .long_macro_ng_enb_id => |bs| {
                    result.nge_nb_id = try prefixHex(allocator, "LMacroNGeNB-", bs);
                },
                else => {},
            }
        },
        .global_n3_iwf_id => |n3iwf| {
            result.plmn_id = try conv_plmn_id.plmnIdToModels(allocator, n3iwf.plmn_identity);
            switch (n3iwf.n3_iwf_id) {
                .n3_iwf_id => |bs| {
                    result.n3_iwf_id = try conv_bit_string.bitStringToHex(allocator, bs);
                },
                else => {},
            }
        },
        else => {},
    }
    return result;
}

/// Convert model GlobalRanNodeId into NGAP GlobalRANNodeID, choosing the
/// gNB / ng-eNB / N3IWF branch based on populated fields.
pub fn ranIdToNgap(allocator: std.mem.Allocator, model: models.GlobalRanNodeId) Error!ngap.GlobalRANNodeID {
    if (model.gnb_id) |gnb_model| {
        if (gnb_model.bit_length != 0) {
            const plmn = model.plmn_id orelse return error.InvalidInput;
            if (gnb_model.bit_length <= 0) return error.InvalidLength;
            const bs = try conv_bit_string.hexToBitString(allocator, gnb_model.gnb_value, @intCast(gnb_model.bit_length));
            const gnb = try allocator.create(ngap.GlobalGNB_ID);
            gnb.* = .{
                .plmn_identity = try conv_plmn_id.plmnIdToNgap(allocator, plmn),
                .gnb_id = .{ .gnb_id = bs },
            };
            return .{ .global_gnb_id = gnb };
        }
    }
    if (model.nge_nb_id.len > 0) {
        const plmn = model.plmn_id orelse return error.InvalidInput;
        const value = model.nge_nb_id;
        const ng_enb = try allocator.create(ngap.GlobalNgENB_ID);
        if (std.mem.startsWith(u8, value, "MacroNGeNB-")) {
            const bs = try conv_bit_string.hexToBitString(allocator, value[11..], 18);
            ng_enb.* = .{
                .plmn_identity = try conv_plmn_id.plmnIdToNgap(allocator, plmn),
                .ng_enb_id = .{ .macro_ng_enb_id = bs },
            };
            return .{ .global_ng_enb_id = ng_enb };
        }
        if (std.mem.startsWith(u8, value, "SMacroNGeNB-")) {
            const bs = try conv_bit_string.hexToBitString(allocator, value[12..], 20);
            ng_enb.* = .{
                .plmn_identity = try conv_plmn_id.plmnIdToNgap(allocator, plmn),
                .ng_enb_id = .{ .short_macro_ng_enb_id = bs },
            };
            return .{ .global_ng_enb_id = ng_enb };
        }
        if (std.mem.startsWith(u8, value, "LMacroNGeNB-")) {
            const bs = try conv_bit_string.hexToBitString(allocator, value[12..], 21);
            ng_enb.* = .{
                .plmn_identity = try conv_plmn_id.plmnIdToNgap(allocator, plmn),
                .ng_enb_id = .{ .long_macro_ng_enb_id = bs },
            };
            return .{ .global_ng_enb_id = ng_enb };
        }
        return error.InvalidInput;
    }
    if (model.n3_iwf_id.len > 0) {
        const plmn = model.plmn_id orelse return error.InvalidInput;
        const bit_length = model.n3_iwf_id.len * 4;
        const bs = try conv_bit_string.hexToBitString(allocator, model.n3_iwf_id, bit_length);
        const n3iwf = try allocator.create(ngap.GlobalN3IWF_ID);
        n3iwf.* = .{
            .plmn_identity = try conv_plmn_id.plmnIdToNgap(allocator, plmn),
            .n3_iwf_id = .{ .n3_iwf_id = bs },
        };
        return .{ .global_n3_iwf_id = n3iwf };
    }
    return .none;
}
