const std = @import("std");
const m = @import("f1ap");

test "f1ap validation mandatory mismatch and duplicate" {
    var msg = m.F1SetupRequest{};
    try std.testing.expectError(error.ConstraintViolation, msg.validate());
    var ie = m.F1SetupRequestIEs{
        .id = m.ProtocolIEID_id_TransactionID,
        .criticality = m.CriticalityReject,
    };
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    const val: m.TransactionID = 3;
    ie.value = .{ .transaction_id = val };
    try ie.validate();
    ie.criticality = m.CriticalityIgnore;
    try std.testing.expectError(error.ConstraintViolation, ie.validate());
    ie.criticality = m.CriticalityReject;
    var items = [_]m.F1SetupRequestIEs{ ie, ie };
    msg.protocol_i_es = items[0..];
    try std.testing.expectError(error.ConstraintViolation, msg.validate());
}
