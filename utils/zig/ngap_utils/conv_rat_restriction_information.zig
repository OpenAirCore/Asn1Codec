const ngap = @import("ngap");
const models = @import("models.zig");

/// Encode a model RatType as NGAP RATRestrictionInformation. Currently only
/// EUTRA (bit 8) and NR (bit 7) are supported; other types yield an empty
/// BIT STRING.
pub fn ratRestrictionInformationToNgap(rat_type: models.RatType) ngap.RATRestrictionInformation {
    return switch (rat_type) {
        .eutra => .{ .data = &.{0x80}, .bit_len = 8 },
        .nr => .{ .data = &.{0x40}, .bit_len = 8 },
        else => .{},
    };
}
