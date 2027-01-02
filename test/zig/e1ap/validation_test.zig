const std = @import("std");
const m = @import("e1ap");

test "e1ap validation mandatory mismatch and duplicate" {
    var msg = m.BearerContextSetupRequest{};
    try std.testing.expectError(error.ConstraintViolation, msg.validate());
    var ie = m.BearerContextSetupRequestIEs{
        .id = m.ProtocolIEID_id_gNB_CU_CP_UE_E1AP_ID,
        .criticality = m.CriticalityReject,
    };
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    const id: m.GNB_CU_CP_UE_E1AP_ID = 3;
    ie.value = .{ .gnb_cu_cp_ue_e1_ap_id = id };
    try ie.validate();
    ie.criticality = m.CriticalityIgnore;
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    ie.criticality = m.CriticalityReject;
    var items = [_]m.BearerContextSetupRequestIEs{ ie, ie };
    msg.protocol_i_es = items[0..];
    try std.testing.expectError(error.ConstraintViolation, msg.validate());
}
