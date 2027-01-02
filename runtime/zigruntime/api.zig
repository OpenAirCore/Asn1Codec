const std = @import("std");
const types = @import("types.zig");
const encoder = @import("encoder.zig");
const decoder = @import("decoder.zig");
const scratch = @import("scratch.zig");

const Allocator = types.Allocator;
const Encoding = types.Encoding;
const EncodeOptions = types.EncodeOptions;
const DecodeOptions = types.DecodeOptions;
const Diagnostic = types.Diagnostic;
const Error = types.Error;
const DecodeBudget = types.DecodeBudget;
const Encoder = encoder.Encoder;
const Decoder = decoder.Decoder;

/// A decoded value together with the arena that owns all nested allocations.
/// The `value` remains valid until `deinit()` is called; `deinit()` must not be
/// called more than once.
pub fn Decoded(comptime T: type) type {
    return struct {
        arena: std.heap.ArenaAllocator,
        value: T,

        pub fn deinit(self: *@This()) void {
            self.arena.deinit();
        }
    };
}

pub fn encodeAlloc(
    comptime T: type,
    allocator: Allocator,
    default_encoding: Encoding,
    value: *const T,
    options: EncodeOptions,
    diag: ?*Diagnostic,
    comptime encodeFn: fn (*Encoder, *const T) Error!void,
) Error![]u8 {
    if (diag) |d| d.clear();
    var enc = Encoder.initCapacity(allocator, options.encoding orelse default_encoding, options.initial_capacity, diag);
    defer enc.deinit();
    try encodeFn(&enc, value);
    return enc.toOwnedSlice();
}

/// Encode into a caller-provided buffer without allocating output storage.
/// Returns the number of bytes written. Fails with `error.BufferOverflow` when
/// the buffer is too small.
pub fn encodeInto(
    comptime T: type,
    default_encoding: Encoding,
    value: *const T,
    out: []u8,
    options: EncodeOptions,
    diag: ?*Diagnostic,
    comptime encodeFn: fn (*Encoder, *const T) Error!void,
) Error!usize {
    if (diag) |d| d.clear();
    var scratch_buf: [8 * 1024]u8 = undefined;
    var scratch_alloc = scratch.ScratchAllocator.init(
        &scratch_buf,
        options.scratch_allocator orelse std.heap.page_allocator,
    );
    var enc = Encoder.initBufferWithAllocator(out, options.encoding orelse default_encoding, scratch_alloc.allocator(), diag);
    defer enc.deinit();
    try encodeFn(&enc, value);
    return enc.byteLen();
}

fn decodeWith(
    comptime T: type,
    allocator: Allocator,
    default_encoding: Encoding,
    input: []const u8,
    options: DecodeOptions,
    diag: ?*Diagnostic,
    comptime decodeFn: fn (*Decoder) Error!T,
    comptime validateFn: fn (*const T) Error!void,
) Error!T {
    if (diag) |d| d.clear();
    var budget = DecodeBudget.init(options.limits);
    var dec = Decoder.init(allocator, input, options.encoding orelse default_encoding, &budget, diag);
    const value = try decodeFn(&dec);
    if (options.require_full_input and dec.remainingBits() >= 8) {
        return dec.fail(error.TrailingData);
    }
    if (options.require_zero_padding and !dec.remainingBitsAreZero()) {
        return dec.fail(error.TrailingData);
    }
    if (options.validate_after_decode) {
        validateFn(&value) catch |e| return dec.fail(e);
    }
    return value;
}

pub fn decodeOwned(
    comptime T: type,
    backing_allocator: Allocator,
    default_encoding: Encoding,
    input: []const u8,
    options: DecodeOptions,
    diag: ?*Diagnostic,
    comptime decodeFn: fn (*Decoder) Error!T,
    comptime validateFn: fn (*const T) Error!void,
) Error!Decoded(T) {
    if (diag) |d| d.clear();
    var result: Decoded(T) = .{
        .arena = std.heap.ArenaAllocator.init(backing_allocator),
        .value = undefined,
    };
    errdefer result.arena.deinit();
    result.value = try decodeWith(T, result.arena.allocator(), default_encoding, input, options, diag, decodeFn, validateFn);
    return result;
}

/// Decode using a caller-owned arena. The caller controls the arena lifetime
/// and can reuse it with `arena.reset(.retain_capacity)` between messages.
pub fn decodeWithArena(
    comptime T: type,
    arena: *std.heap.ArenaAllocator,
    default_encoding: Encoding,
    input: []const u8,
    options: DecodeOptions,
    diag: ?*Diagnostic,
    comptime decodeFn: fn (*Decoder) Error!T,
    comptime validateFn: fn (*const T) Error!void,
) Error!T {
    return decodeWith(T, arena.allocator(), default_encoding, input, options, diag, decodeFn, validateFn);
}

/// Backward-compatible alias for `decodeWithArena`.
pub fn decodeOwnedWithArena(
    comptime T: type,
    arena: *std.heap.ArenaAllocator,
    default_encoding: Encoding,
    input: []const u8,
    options: DecodeOptions,
    diag: ?*Diagnostic,
    comptime decodeFn: fn (*Decoder) Error!T,
    comptime validateFn: fn (*const T) Error!void,
) Error!T {
    return decodeWithArena(T, arena, default_encoding, input, options, diag, decodeFn, validateFn);
}

/// Decode using a caller-provided allocator. Nested allocations are not freed
/// automatically; pass an arena allocator unless you manage them yourself.
pub fn decodeWithAllocator(
    comptime T: type,
    allocator: Allocator,
    default_encoding: Encoding,
    input: []const u8,
    options: DecodeOptions,
    diag: ?*Diagnostic,
    comptime decodeFn: fn (*Decoder) Error!T,
    comptime validateFn: fn (*const T) Error!void,
) Error!T {
    return decodeWith(T, allocator, default_encoding, input, options, diag, decodeFn, validateFn);
}

/// Backward-compatible alias for `decodeWithAllocator`.
pub fn decodeInto(
    comptime T: type,
    allocator: Allocator,
    default_encoding: Encoding,
    input: []const u8,
    options: DecodeOptions,
    diag: ?*Diagnostic,
    comptime decodeFn: fn (*Decoder) Error!T,
    comptime validateFn: fn (*const T) Error!void,
) Error!T {
    return decodeWithAllocator(T, allocator, default_encoding, input, options, diag, decodeFn, validateFn);
}
