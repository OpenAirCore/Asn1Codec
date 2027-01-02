const types = @import("types.zig");
const Error = types.Error;

/// Select opaque passthrough for a generated type with exactly one CONTAINING
/// field. The generated type must provide `setContainingRaw`.
pub fn setContainingRaw(seq: anytype, data: []const u8) Error!void {
    const T = @TypeOf(seq);
    switch (@typeInfo(T)) {
        .optional => {
            if (seq) |value| return setContainingRaw(value, data);
            return error.InvalidInput;
        },
        .pointer => |ptr| {
            if (comptime @hasDecl(ptr.child, "setContainingRaw")) {
                seq.setContainingRaw(data);
                return;
            }
            return error.InvalidInput;
        },
        else => return error.InvalidInput,
    }
}

/// Return the preserved opaque CONTAINING payload, if any.
pub fn getContainingRaw(seq: anytype) Error!?[]const u8 {
    const T = @TypeOf(seq);
    switch (@typeInfo(T)) {
        .optional => {
            if (seq) |value| return getContainingRaw(value);
            return error.InvalidInput;
        },
        .pointer => |ptr| {
            if (comptime @hasDecl(ptr.child, "getContainingRaw")) {
                return seq.getContainingRaw();
            }
            return error.InvalidInput;
        },
        else => return error.InvalidInput,
    }
}
