const std = @import("std");
const types = @import("types.zig");
const encoder = @import("encoder.zig");
const decoder = @import("decoder.zig");
const bit_util = @import("bit_util.zig");

const Encoder = encoder.Encoder;
const Decoder = decoder.Decoder;
const Error = types.Error;
const nextFragmentLen = bit_util.nextFragmentLen;

pub fn encodeList(
    enc: *Encoder,
    comptime T: type,
    values: []const T,
    min_in: i64,
    max_in: i64,
    extensible: bool,
    comptime encodeFn: fn (*Encoder, *const T) Error!void,
) Error!void {
    var min = min_in;
    var max = max_in;
    const n: i64 = std.math.cast(i64, values.len) orelse return enc.fail(error.ConstraintViolation);
    const ext = n < min or (max >= 0 and n > max);
    if (extensible) {
        try enc.encodeBoolean(ext);
        if (ext) {
            min = 0;
            max = -1;
        }
    } else if (ext) {
        return enc.fail(error.ConstraintViolation);
    }
    if (max >= 0 and max < 65536) {
        try enc.encodeConstrainedInt(n, min, max);
        for (values, 0..) |*item, idx| {
            enc.current_list_index = idx;
            encodeFn(enc, item) catch |e| return e;
        }
        enc.current_list_index = null;
        return;
    }
    var offset: usize = 0;
    while (true) {
        const remaining = values.len - offset;
        const chunk = nextFragmentLen(remaining);
        if (enc.encoding == .aper) enc.alignToByte();
        try enc.encodeLengthDeterminant(@intCast(chunk));
        var i: usize = 0;
        while (i < chunk) : (i += 1) {
            enc.current_list_index = offset + i;
            encodeFn(enc, &values[offset + i]) catch |e| return e;
        }
        offset += chunk;
        if (chunk < 16384) {
            enc.current_list_index = null;
            return;
        }
    }
}

pub fn decodeList(
    dec: *Decoder,
    comptime T: type,
    min_in: i64,
    max_in: i64,
    extensible: bool,
    comptime decodeFn: fn (*Decoder) Error!T,
) Error![]T {
    var min = min_in;
    var max = max_in;
    if (extensible) {
        const ext = try dec.decodeBoolean();
        if (ext) {
            min = 0;
            max = -1;
        }
    }
    if (max >= 0 and max < 65536) {
        const n = try dec.decodeConstrainedInt(min, max);
        if (n < 0) return dec.fail(error.ConstraintViolation);
        const count: usize = std.math.cast(usize, n) orelse return dec.fail(error.ConstraintViolation);
        const out = try dec.allocSlice(T, count);
        errdefer dec.allocator.free(out);
        var i: usize = 0;
        while (i < count) : (i += 1) {
            dec.current_list_index = i;
            out[i] = decodeFn(dec) catch |e| return e;
        }
        dec.current_list_index = null;
        return out;
    }
    var out: std.ArrayList(T) = .empty;
    errdefer out.deinit(dec.allocator);
    while (true) {
        var n: i64 = 0;
        var fragmented = false;
        if (max >= 0 and max < 65536) {
            n = try dec.decodeConstrainedInt(min, max);
        } else {
            if (dec.encoding == .aper) dec.alignToByte();
            const res = try dec.decodeLengthDeterminant();
            n = res.len;
            fragmented = res.fragmented;
        }
        if (n < 0) return dec.fail(error.ConstraintViolation);
        const count: usize = std.math.cast(usize, n) orelse return dec.fail(error.ConstraintViolation);
        dec.budget.checkAllocation(count, @sizeOf(T)) catch |e| return dec.fail(e);
        if (out.items.len + count > dec.budget.limits.max_elements) return dec.fail(error.ResourceLimit);
        const start = out.items.len;
        out.resize(dec.allocator, start + count) catch return dec.fail(error.OutOfMemory);
        var i: usize = 0;
        while (i < count) : (i += 1) {
            dec.current_list_index = start + i;
            out.items[start + i] = decodeFn(dec) catch |e| return e;
        }
        dec.current_list_index = null;
        if (!fragmented) {
            const total: i64 = std.math.cast(i64, out.items.len) orelse return dec.fail(error.ConstraintViolation);
            if (total < min or (max >= 0 and total > max)) return dec.fail(error.ConstraintViolation);
            return out.toOwnedSlice(dec.allocator) catch return dec.fail(error.OutOfMemory);
        }
    }
}
