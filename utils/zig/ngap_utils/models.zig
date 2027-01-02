//! Lightweight Zig equivalents of the model structs used by
//! `utils/go/ngaputils` (`utils/go/ngaputils/models`). Keeping them local avoids coupling
//! the Zig codec package to an external model-generator dependency.

pub const PlmnId = struct {
    mcc: []const u8 = "",
    mnc: []const u8 = "",
};

pub const Snssai = struct {
    sst: u8 = 0,
    sd: []const u8 = "",
};

pub const AllowedSnssai = struct {
    allowed_snssai: ?Snssai = null,
};

pub const GNbId = struct {
    bit_length: i32 = 0,
    gnb_value: []const u8 = "",
};

pub const GlobalRanNodeId = struct {
    plmn_id: ?PlmnId = null,
    gnb_id: ?GNbId = null,
    nge_nb_id: []const u8 = "",
    n3_iwf_id: []const u8 = "",
};

pub const Tai = struct {
    plmn_id: ?PlmnId = null,
    tac: []const u8 = "",
};

pub const RatType = enum {
    eutra,
    nr,
    wlan,
    other,
};

pub const TraceDepth = enum {
    minimum,
    medium,
    maximum,
    minimum_wo_vendor_extension,
    medium_wo_vendor_extension,
    maximum_wo_vendor_extension,
};

pub const TraceData = struct {
    trace_ref: []const u8 = "",
    trace_depth: TraceDepth = .minimum,
    interface_list: []const u8 = "",
    collection_entity_ipv4_addr: []const u8 = "",
    collection_entity_ipv6_addr: []const u8 = "",
};
