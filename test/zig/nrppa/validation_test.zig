const std = @import("std");
const m = @import("nrppa");

test "nrppa validation mismatch and duplicate" {
    const misc: m.CauseMisc = m.CauseMiscUnspecified;
    var cause = m.Cause{ .misc = misc };
    var ie = m.ErrorIndication_IEs{
        .id = m.ProtocolIEID_id_Cause,
        .criticality = m.CriticalityIgnore,
    };
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    ie.value = .{ .cause = &cause };
    try ie.validate();
    ie.criticality = m.CriticalityReject;
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    ie.criticality = m.CriticalityIgnore;
    var items = [_]m.ErrorIndication_IEs{ ie, ie };
    var msg = m.ErrorIndication{ .protocol_i_es = items[0..] };
    try std.testing.expectError(error.ConstraintViolation, msg.validate());
}
