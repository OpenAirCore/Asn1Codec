const std = @import("std");
const ngap = @import("ngap");
const models = @import("models.zig");
const types = @import("types.zig");
const hex = @import("hex.zig");
const Error = types.Error;

/// Encode a model Snssai as NGAP S-NSSAI. An empty SD string omits SD.
pub fn snssaiToNgap(allocator: std.mem.Allocator, snssai: models.Snssai) Error!ngap.S_NSSAI {
    const sst = try allocator.alloc(u8, 1);
    sst[0] = snssai.sst;
    var result: ngap.S_NSSAI = .{ .sst = sst };
    if (snssai.sd.len > 0) {
        result.sd = try hex.decodeAlloc(allocator, snssai.sd);
    }
    return result;
}

/// Decode NGAP S-NSSAI into a model Snssai (SST = first byte, SD = hex string).
pub fn snssaiToModels(allocator: std.mem.Allocator, snssai: ngap.S_NSSAI) Error!models.Snssai {
    const sst: u8 = if (snssai.sst.len > 0) snssai.sst[0] else 0;
    var sd: []const u8 = "";
    if (snssai.sd) |sd_bytes| {
        sd = try hex.encodeAlloc(allocator, sd_bytes);
    }
    return .{ .sst = sst, .sd = sd };
}

/// Convert a list of model AllowedSnssai items to NGAP AllowedNSSAI.
/// Items with a null inner Snssai are skipped.
pub fn allowedNssaiToNgap(allocator: std.mem.Allocator, allowed: []const models.AllowedSnssai) Error!ngap.AllowedNSSAI {
    var count: usize = 0;
    for (allowed) |item| {
        if (item.allowed_snssai != null) count += 1;
    }
    const out = try allocator.alloc(ngap.AllowedNSSAI_Item, count);
    var index: usize = 0;
    for (allowed) |item| {
        if (item.allowed_snssai) |snssai| {
            out[index] = .{ .s_nssai = try snssaiToNgap(allocator, snssai) };
            index += 1;
        }
    }
    return out;
}

/// Convert NGAP AllowedNSSAI to a list of model AllowedSnssai items.
pub fn allowedNssaiToModels(allocator: std.mem.Allocator, allowed: []const ngap.AllowedNSSAI_Item) Error![]models.AllowedSnssai {
    const out = try allocator.alloc(models.AllowedSnssai, allowed.len);
    for (allowed, 0..) |item, i| {
        out[i] = .{ .allowed_snssai = try snssaiToModels(allocator, item.s_nssai) };
    }
    return out;
}
