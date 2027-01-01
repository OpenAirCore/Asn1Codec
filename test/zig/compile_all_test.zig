const std = @import("std");

test "compile all generated packages" {
    @setEvalBranchQuota(10_000_000);
    std.testing.refAllDecls(@import("ngap"));
    std.testing.refAllDecls(@import("s1ap"));
    std.testing.refAllDecls(@import("rrc_5g"));
    std.testing.refAllDecls(@import("rrc_4g"));
    std.testing.refAllDecls(@import("f1ap"));
    std.testing.refAllDecls(@import("xnap"));
    std.testing.refAllDecls(@import("e1ap"));
    std.testing.refAllDecls(@import("lpp"));
    std.testing.refAllDecls(@import("nrppa"));
}
