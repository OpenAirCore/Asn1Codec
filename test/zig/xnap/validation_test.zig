const std = @import("std");
const m = @import("xnap");

test "xnap validation mandatory mismatch and duplicate" {
    var msg = m.XnSetupRequest{};
    try std.testing.expectError(error.ConstraintViolation, msg.validate());
    var ie = m.XnSetupRequest_IEs{
        .id = m.ProtocolIEID_id_GlobalNG_RAN_node_ID,
        .criticality = m.CriticalityReject,
    };
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    var gnb = m.GlobalgNB_ID{};
    var node = m.GlobalNG_RANNode_ID{
        .gnb = &gnb,
    };
    ie.value = .{ .global_ng_ran_node_id = &node };
    try ie.validate();
    ie.criticality = m.CriticalityIgnore;
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    ie.criticality = m.CriticalityReject;
    var items = [_]m.XnSetupRequest_IEs{ ie, ie };
    msg.protocol_i_es = items[0..];
    try std.testing.expectError(error.ConstraintViolation, msg.validate());
}
