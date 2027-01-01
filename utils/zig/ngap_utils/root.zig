//! Zig NGAP conversion utilities analogous to `utils/go/ngaputils`.
//!
//! Functions that produce NGAP values with slices or model strings take a
//! `std.mem.Allocator`; callers own the returned allocations (using an arena
//! allocator for message construction is recommended).

const models = @import("models.zig");

pub const Error = @import("types.zig").Error;
pub const models_mod = models;

pub const PlmnId = models.PlmnId;
pub const Snssai = models.Snssai;
pub const AllowedSnssai = models.AllowedSnssai;
pub const GNbId = models.GNbId;
pub const GlobalRanNodeId = models.GlobalRanNodeId;
pub const Tai = models.Tai;
pub const RatType = models.RatType;
pub const TraceDepth = models.TraceDepth;
pub const TraceData = models.TraceData;

pub const AmfIdBits = @import("conv_amf_id.zig").AmfIdBits;
pub const amfIdToNgap = @import("conv_amf_id.zig").amfIdToNgap;
pub const amfIdToModels = @import("conv_amf_id.zig").amfIdToModels;

pub const bitStringToHex = @import("conv_bit_string.zig").bitStringToHex;
pub const gnbIdBitStringToHex = @import("conv_bit_string.zig").gnbIdBitStringToHex;
pub const hexToBitString = @import("conv_bit_string.zig").hexToBitString;
pub const byteToBitString = @import("conv_bit_string.zig").byteToBitString;

pub const IpAddressStrings = @import("conv_ip_address.zig").IpAddressStrings;
pub const ipAddressToString = @import("conv_ip_address.zig").ipAddressToString;
pub const ipAddressToNgap = @import("conv_ip_address.zig").ipAddressToNgap;

pub const plmnIdToNgap = @import("conv_plmn_id.zig").plmnIdToNgap;
pub const plmnIdToModels = @import("conv_plmn_id.zig").plmnIdToModels;

pub const portNumberToInt = @import("conv_port_number.zig").portNumberToInt;
pub const portNumberToNgap = @import("conv_port_number.zig").portNumberToNgap;

pub const timeStampToInt32 = @import("conv_time_stamp.zig").timeStampToInt32;
pub const timeStampToNgap = @import("conv_time_stamp.zig").timeStampToNgap;

pub const ratRestrictionInformationToNgap = @import("conv_rat_restriction_information.zig").ratRestrictionInformationToNgap;

pub const ranIdToModels = @import("conv_ran_id.zig").ranIdToModels;
pub const ranIdToNgap = @import("conv_ran_id.zig").ranIdToNgap;

pub const snssaiToNgap = @import("conv_snssai.zig").snssaiToNgap;
pub const snssaiToModels = @import("conv_snssai.zig").snssaiToModels;
pub const allowedNssaiToNgap = @import("conv_snssai.zig").allowedNssaiToNgap;
pub const allowedNssaiToModels = @import("conv_snssai.zig").allowedNssaiToModels;

pub const taiToNgap = @import("conv_tai.zig").taiToNgap;
pub const taiToModels = @import("conv_tai.zig").taiToModels;

pub const traceDataToNgap = @import("conv_trace_data.zig").traceDataToNgap;
pub const traceDataToModels = @import("conv_trace_data.zig").traceDataToModels;

pub const ueAmbrToInt64 = @import("conv_ue_ambr.zig").ueAmbrToInt64;

pub const setContainingRaw = @import("containing.zig").setContainingRaw;
pub const getContainingRaw = @import("containing.zig").getContainingRaw;
