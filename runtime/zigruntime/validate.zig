const types = @import("types.zig");
const Error = types.Error;

/// Return true when two elements of `items` have the same value in `field`.
pub fn hasDuplicateField(items: anytype, comptime field: []const u8) bool {
    for (items, 0..) |item, i| {
        for (items[0..i]) |prev| {
            if (@field(prev, field) == @field(item, field)) return true;
        }
    }
    return false;
}

/// Return true when any element of `items` has `value` in `field`.
pub fn containsFieldValue(items: anytype, comptime field: []const u8, value: anytype) bool {
    for (items) |item| {
        if (@field(item, field) == value) return true;
    }
    return false;
}

/// Validate each element with the generated validator function.
pub fn validateAll(items: anytype, comptime validateFn: anytype) Error!void {
    for (items) |*item| {
        validateFn(item) catch return error.ConstraintViolation;
    }
}
