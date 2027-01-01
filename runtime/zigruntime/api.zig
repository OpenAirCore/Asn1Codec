const std = @import("std");
const types = @import("types.zig");
const encoder = @import("encoder.zig");
const decoder = @import("decoder.zig");

const Allocator = types.Allocator;
const Encoding = types.Encoding;
const EncodeOptions = types.EncodeOptions;
const DecodeOptions = types.DecodeOptions;
const Diagnostic = types.Diagnostic;
const Error = types.Error;
const DecodeBudget = types.DecodeBudget;
const Encoder = encoder.Encoder;
const Decoder = decoder.Decoder;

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
    var enc = Encoder.init(allocator, options.encoding orelse default_encoding, diag);
    defer enc.deinit();
    try encodeFn(&enc, value);
    return enc.toOwnedSlice();
}

pub fn decodeOwned(
    comptime T: type,
    backing_allocator: Allocator,
    default_encoding: Encoding,
    input: []const u8,
    options: DecodeOptions,
    diag: ?*Diagnostic,
    comptime decodeFn: fn (*Decoder) Error!T,
) Error!Decoded(T) {
    if (diag) |d| d.clear();
    var result: Decoded(T) = .{
        .arena = std.heap.ArenaAllocator.init(backing_allocator),
        .value = undefined,
    };
    errdefer result.arena.deinit();
    var budget = DecodeBudget.init(options.limits);
    var dec = Decoder.init(result.arena.allocator(), input, options.encoding orelse default_encoding, &budget, diag);
    result.value = try decodeFn(&dec);
    return result;
}
