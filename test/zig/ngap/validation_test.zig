const std = @import("std");
const m = @import("ngap");
const runtime = m.runtime;

test "ngap validation mandatory mismatch and duplicate" {
    var msg = m.InitialUEMessage{};
    try std.testing.expectError(error.ConstraintViolation, msg.validate());
    var ie = m.InitialUEMessage_IEs{
        .id = m.ProtocolIEID_id_RAN_UE_NGAP_ID,
        .criticality = m.CriticalityReject,
    };
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    const val: m.RAN_UE_NGAP_ID = 3;
    ie.value = .{ .ran_ue_ngap_id = val };
    try ie.validate();
    ie.criticality = m.CriticalityIgnore;
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    ie.criticality = m.CriticalityReject;
    var items = [_]m.InitialUEMessage_IEs{ ie, ie };
    msg.protocol_i_es = items[0..];
    try std.testing.expectError(error.ConstraintViolation, msg.validate());
}
