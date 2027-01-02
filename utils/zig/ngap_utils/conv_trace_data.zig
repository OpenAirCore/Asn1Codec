const std = @import("std");
const ngap = @import("ngap");
const models = @import("models.zig");
const types = @import("types.zig");
const hex = @import("hex.zig");
const conv_plmn_id = @import("conv_plmn_id.zig");
const conv_ip_address = @import("conv_ip_address.zig");
const Error = types.Error;

/// Encode model TraceData + Trace Recording Session Reference (4 hex chars)
/// as NGAP TraceActivation.
pub fn traceDataToNgap(allocator: std.mem.Allocator, trace_data: models.TraceData, trsr: []const u8) Error!ngap.TraceActivation {
    if (trsr.len != 4) return error.InvalidLength;

    const dash = std.mem.indexOfScalar(u8, trace_data.trace_ref, '-') orelse return error.InvalidInput;
    if (std.mem.indexOfScalarPos(u8, trace_data.trace_ref, dash + 1, '-') != null) return error.InvalidInput;
    const mccmnc = trace_data.trace_ref[0..dash];
    const trace_id_text = trace_data.trace_ref[dash + 1 ..];
    if (mccmnc.len < 5 or mccmnc.len > 6) return error.InvalidInput;

    const plmn = try conv_plmn_id.plmnIdToNgap(allocator, .{
        .mcc = mccmnc[0..3],
        .mnc = mccmnc[3..],
    });
    const trace_id = try hex.decodeAlloc(allocator, trace_id_text);
    const trsr_bytes = try hex.decodeAlloc(allocator, trsr);

    const trace_id_all = try allocator.alloc(u8, plmn.len + trace_id.len + trsr_bytes.len);
    @memcpy(trace_id_all[0..plmn.len], plmn);
    @memcpy(trace_id_all[plmn.len .. plmn.len + trace_id.len], trace_id);
    @memcpy(trace_id_all[plmn.len + trace_id.len ..], trsr_bytes);

    const interface_bytes = try hex.decodeAlloc(allocator, trace_data.interface_list);
    const ip_addr = try conv_ip_address.ipAddressToNgap(
        allocator,
        trace_data.collection_entity_ipv4_addr,
        trace_data.collection_entity_ipv6_addr,
    );

    const depth: ngap.TraceDepth = switch (trace_data.trace_depth) {
        .minimum => ngap.TraceDepthMinimum,
        .medium => ngap.TraceDepthMedium,
        .maximum => ngap.TraceDepthMaximum,
        .minimum_wo_vendor_extension => ngap.TraceDepthMinimumWithoutVendorSpecificExtension,
        .medium_wo_vendor_extension => ngap.TraceDepthMediumWithoutVendorSpecificExtension,
        .maximum_wo_vendor_extension => ngap.TraceDepthMaximumWithoutVendorSpecificExtension,
    };

    return .{
        .ngran_trace_id = trace_id_all,
        .interfaces_to_trace = .{ .data = interface_bytes, .bit_len = 8 },
        .trace_depth = depth,
        .trace_collection_entity_ip_address = ip_addr,
    };
}

/// Convert NGAP TraceActivation back to model TraceData (the TRSR is not
/// stored in the model; the caller keeps it separately).
pub fn traceDataToModels(allocator: std.mem.Allocator, activation: ngap.TraceActivation) Error!models.TraceData {
    var result: models.TraceData = .{};

    if (activation.ngran_trace_id.len >= 6) {
        const plmn = try conv_plmn_id.plmnIdToModels(allocator, activation.ngran_trace_id[0..3]);
        const trace_hex = try hex.encodeAlloc(allocator, activation.ngran_trace_id[3..6]);
        const total = plmn.mcc.len + plmn.mnc.len + 1 + trace_hex.len;
        const trace_ref = try allocator.alloc(u8, total);
        var offset: usize = 0;
        @memcpy(trace_ref[offset .. offset + plmn.mcc.len], plmn.mcc);
        offset += plmn.mcc.len;
        @memcpy(trace_ref[offset .. offset + plmn.mnc.len], plmn.mnc);
        offset += plmn.mnc.len;
        trace_ref[offset] = '-';
        offset += 1;
        @memcpy(trace_ref[offset..], trace_hex);
        result.trace_ref = trace_ref;
    }

    if (activation.interfaces_to_trace.bit_len >= 8 and activation.interfaces_to_trace.data.len > 0) {
        result.interface_list = try hex.encodeAlloc(allocator, activation.interfaces_to_trace.data[0..1]);
    }

    const ips = try conv_ip_address.ipAddressToString(allocator, activation.trace_collection_entity_ip_address);
    if (ips.ipv4) |v4| result.collection_entity_ipv4_addr = v4;
    if (ips.ipv6) |v6| result.collection_entity_ipv6_addr = v6;

    result.trace_depth = switch (activation.trace_depth) {
        ngap.TraceDepthMinimum => .minimum,
        ngap.TraceDepthMedium => .medium,
        ngap.TraceDepthMaximum => .maximum,
        ngap.TraceDepthMinimumWithoutVendorSpecificExtension => .minimum_wo_vendor_extension,
        ngap.TraceDepthMediumWithoutVendorSpecificExtension => .medium_wo_vendor_extension,
        ngap.TraceDepthMaximumWithoutVendorSpecificExtension => .maximum_wo_vendor_extension,
        else => .minimum,
    };
    return result;
}
