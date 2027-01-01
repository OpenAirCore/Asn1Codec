const std = @import("std");
const m = @import("rrc_4g");

test "rrc_4g package import" {
    try std.testing.expect(m.default_encoding == .uper);
}
