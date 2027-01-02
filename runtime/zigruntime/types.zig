const std = @import("std");

pub const Allocator = std.mem.Allocator;

pub const Error = error{
    OutOfMemory,
    BufferUnderflow,
    BufferOverflow,
    TrailingData,
    ConstraintViolation,
    ResourceLimit,
    InvalidEnum,
    Unsupported,
};

pub const Encoding = enum {
    uper,
    aper,
};

pub const Limits = struct {
    max_allocated_bytes: usize = 64 << 20,
    max_elements: usize = 1 << 20,
    max_depth: usize = 128,

    pub fn normalized(self: Limits) Limits {
        var out = self;
        if (out.max_allocated_bytes == 0) out.max_allocated_bytes = 64 << 20;
        if (out.max_elements == 0) out.max_elements = 1 << 20;
        if (out.max_depth == 0) out.max_depth = 128;
        return out;
    }
};

pub const DecodeOptions = struct {
    encoding: ?Encoding = null,
    limits: Limits = .{},
    /// Run the generated `validate` pass after wire decoding.
    validate_after_decode: bool = false,
    /// Reject input that contains whole unconsumed trailing bytes.
    require_full_input: bool = false,
    /// Reject non-zero trailing/padding bits after the decoded value.
    require_zero_padding: bool = false,
};

pub const EncodeOptions = struct {
    encoding: ?Encoding = null,
    /// Initial output capacity hint for `encodeAlloc`.
    initial_capacity: usize = 0,
    /// Allocator used for nested temporary encoders in `encodeInto` after
    /// the internal stack scratch buffer is exhausted.
    scratch_allocator: ?Allocator = null,
};

pub const DecodeBudget = struct {
    limits: Limits,
    allocated: usize = 0,
    depth: usize = 0,

    pub fn init(limits: Limits) DecodeBudget {
        return .{ .limits = limits.normalized() };
    }

    pub fn checkAllocation(self: *DecodeBudget, count: usize, element_bytes: usize) Error!void {
        if (count > self.limits.max_elements) return error.ResourceLimit;
        const bytes = std.math.mul(usize, count, element_bytes) catch return error.ResourceLimit;
        if (bytes > self.limits.max_allocated_bytes - self.allocated) return error.ResourceLimit;
        self.allocated += bytes;
    }

    pub fn enter(self: *DecodeBudget) Error!void {
        if (self.depth >= self.limits.max_depth) return error.ResourceLimit;
        self.depth += 1;
    }

    pub fn leave(self: *DecodeBudget) void {
        if (self.depth > 0) self.depth -= 1;
    }
};

pub const Direction = enum { encode, decode };

pub const Diagnostic = struct {
    present: bool = false,
    direction: Direction = .decode,
    encoding: Encoding = .uper,
    type_name: []const u8 = "",
    path: []const u8 = "",
    list_index: ?usize = null,
    ie_id: ?i64 = null,
    criticality: ?i64 = null,
    procedure_code: ?i64 = null,
    bit_pos: usize = 0,
    remaining_bits: usize = 0,
    code: ?Error = null,

    pub fn clear(self: *Diagnostic) void {
        self.* = .{};
    }
};

pub const UnsupportedValue = struct {};

pub fn unsupported() Error!void {
    return error.Unsupported;
}

pub fn ignore(x: anytype) void {
    _ = x;
}

pub const BitString = struct {
    data: []const u8 = &.{},
    bit_len: usize = 0,

    pub fn eql(self: BitString, other: BitString) bool {
        if (self.bit_len != other.bit_len) return false;
        const full_bytes = self.bit_len / 8;
        const rem = self.bit_len % 8;
        var i: usize = 0;
        while (i < full_bytes) : (i += 1) {
            const a: u8 = if (i < self.data.len) self.data[i] else 0;
            const b: u8 = if (i < other.data.len) other.data[i] else 0;
            if (a != b) return false;
        }
        if (rem != 0) {
            const mask: u8 = @as(u8, 0xff) << @intCast(8 - rem);
            const a: u8 = if (full_bytes < self.data.len) self.data[full_bytes] & mask else 0;
            const b: u8 = if (full_bytes < other.data.len) other.data[full_bytes] & mask else 0;
            if (a != b) return false;
        }
        return true;
    }
};
