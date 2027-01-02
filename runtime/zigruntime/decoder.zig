const std = @import("std");
const types = @import("types.zig");
const bit_util = @import("bit_util.zig");

const Allocator = types.Allocator;
const Encoding = types.Encoding;
const Diagnostic = types.Diagnostic;
const DecodeBudget = types.DecodeBudget;
const Error = types.Error;
const BitString = types.BitString;
const getBit = bit_util.getBit;
const setBit = bit_util.setBit;
const bitLenU64 = bit_util.bitLenU64;
const byteLenForValue = bit_util.byteLenForValue;
const toUsize = bit_util.toUsize;
const decodeTwoComplement = bit_util.decodeTwoComplement;
const typeNameFromPath = bit_util.typeNameFromPath;

pub const Decoder = struct {
    encoding: Encoding,
    allocator: Allocator,
    data: []const u8,
    bit_pos: usize = 0,
    budget: *DecodeBudget,
    diag: ?*Diagnostic = null,
    current_path: []const u8 = "",
    current_list_index: ?usize = null,
    ie_id: ?i64 = null,
    criticality: ?i64 = null,
    procedure_code: ?i64 = null,

    pub fn init(allocator: Allocator, data: []const u8, encoding: Encoding, budget: *DecodeBudget, diag: ?*Diagnostic) Decoder {
        return .{
            .encoding = encoding,
            .allocator = allocator,
            .data = data,
            .budget = budget,
            .diag = diag,
        };
    }

    pub fn child(self: *Decoder, data_in: []const u8) Decoder {
        return .{
            .encoding = self.encoding,
            .allocator = self.allocator,
            .data = data_in,
            .budget = self.budget,
            .diag = self.diag,
            .current_path = self.current_path,
            .current_list_index = self.current_list_index,
            .ie_id = self.ie_id,
            .criticality = self.criticality,
            .procedure_code = self.procedure_code,
        };
    }

    pub fn childNoDiag(self: *Decoder, data_in: []const u8) Decoder {
        var c = self.child(data_in);
        c.diag = null;
        return c;
    }

    pub fn setPath(self: *Decoder, path: []const u8) void {
        self.current_path = path;
    }

    pub fn setIeContext(self: *Decoder, ie_id: ?i64, crit: ?i64) void {
        self.ie_id = ie_id;
        self.criticality = crit;
    }

    pub fn setProcedureContext(self: *Decoder, proc: ?i64, crit: ?i64) void {
        self.procedure_code = proc;
        self.criticality = crit;
    }

    pub fn fail(self: *Decoder, err: Error) Error {
        if (self.diag) |d| {
            if (!d.present) {
                d.present = true;
                d.direction = .decode;
                d.encoding = self.encoding;
                d.path = self.current_path;
                d.type_name = typeNameFromPath(self.current_path);
                d.list_index = self.current_list_index;
                d.ie_id = self.ie_id;
                d.criticality = self.criticality;
                d.procedure_code = self.procedure_code;
                d.bit_pos = self.bit_pos;
                d.remaining_bits = self.remainingBits();
                d.code = err;
            }
        }
        return err;
    }

    pub fn bitLen(self: *const Decoder) usize {
        return self.bit_pos;
    }

    pub fn remainingBits(self: *const Decoder) usize {
        const total = self.data.len * 8;
        if (self.bit_pos >= total) return 0;
        return total - self.bit_pos;
    }

    pub fn remainingBitsAreZero(self: *const Decoder) bool {
        const total = self.data.len * 8;
        var i = self.bit_pos;
        while (i < total) : (i += 1) {
            if (getBit(self.data, i) != 0) return false;
        }
        return true;
    }

    pub fn enter(self: *Decoder) Error!void {
        self.budget.enter() catch |e| return self.fail(e);
    }

    pub fn leave(self: *Decoder) void {
        self.budget.leave();
    }

    pub fn allocSlice(self: *Decoder, comptime T: type, count: usize) Error![]T {
        self.budget.checkAllocation(count, @sizeOf(T)) catch |e| return self.fail(e);
        return self.allocator.alloc(T, count) catch return self.fail(error.OutOfMemory);
    }

    pub fn create(self: *Decoder, comptime T: type) Error!*T {
        self.budget.checkAllocation(1, @sizeOf(T)) catch |e| return self.fail(e);
        return self.allocator.create(T) catch return self.fail(error.OutOfMemory);
    }

    pub fn readBit(self: *Decoder) Error!u1 {
        if (self.bit_pos >= self.data.len * 8) return self.fail(error.BufferUnderflow);
        const bit = getBit(self.data, self.bit_pos);
        self.bit_pos += 1;
        return bit;
    }

    pub fn readBits(self: *Decoder, n: usize) Error!u64 {
        if (n > 64) return self.fail(error.ConstraintViolation);
        if (n > self.remainingBits()) return self.fail(error.BufferUnderflow);
        if (n == 0) return 0;
        var value: u64 = 0;
        var i: usize = 0;
        while (i < n) : (i += 1) {
            value = (value << 1) | @as(u64, getBit(self.data, self.bit_pos));
            self.bit_pos += 1;
        }
        return value;
    }

    pub fn alignToByte(self: *Decoder) void {
        const rem = self.bit_pos % 8;
        if (rem != 0) self.bit_pos += 8 - rem;
    }

    fn checkReadBytes(self: *Decoder, n: usize) Error!void {
        if (n > self.remainingBits() / 8) return self.fail(error.BufferUnderflow);
        self.budget.checkAllocation(n, 1) catch |e| return self.fail(e);
    }

    pub fn readBytes(self: *Decoder, n: usize) Error![]u8 {
        try self.checkReadBytes(n);
        const out = self.allocator.alloc(u8, n) catch return self.fail(error.OutOfMemory);
        if (self.bit_pos % 8 == 0) {
            const start = self.bit_pos / 8;
            @memcpy(out, self.data[start .. start + n]);
            self.bit_pos += n * 8;
            return out;
        }
        var i: usize = 0;
        while (i < n) : (i += 1) {
            const v = try self.readBits(8);
            out[i] = @intCast(v);
        }
        return out;
    }

    pub fn decodeNull(self: *Decoder) Error!void {
        _ = self;
    }

    pub fn decodeBoolean(self: *Decoder) Error!bool {
        return (try self.readBit()) == 1;
    }

    pub fn decodeConstrainedInt(self: *Decoder, min: i64, max: i64) Error!i64 {
        if (min > max) return self.fail(error.ConstraintViolation);
        if (min == max) return min;
        switch (self.encoding) {
            .uper => {
                const rnge = std.math.sub(i64, max, min) catch return self.fail(error.ConstraintViolation);
                const rnge_u: u64 = @intCast(rnge);
                const width = bitLenU64(rnge_u);
                const val = try self.readBits(width);
                if (val > rnge_u) return self.fail(error.ConstraintViolation);
                return std.math.add(i64, min, @intCast(val)) catch return self.fail(error.ConstraintViolation);
            },
            .aper => return self.decodeConstrainedIntAper(min, max),
        }
    }

    fn decodeConstrainedIntAper(self: *Decoder, lb: i64, ub: i64) Error!i64 {
        if (lb > ub) return self.fail(error.ConstraintViolation);
        const rnge = std.math.sub(i64, ub, lb) catch return self.fail(error.ConstraintViolation);
        if (rnge == 0) return lb;
        const rnge_u: u64 = @intCast(rnge);
        var val: u64 = 0;
        if (rnge_u <= 254) {
            const width = bitLenU64(rnge_u);
            val = try self.readBits(width);
        } else if (rnge_u == 255) {
            self.alignToByte();
            val = try self.readBits(8);
        } else if (rnge_u <= 65535) {
            self.alignToByte();
            val = try self.readBits(16);
        } else {
            const range_len = byteLenForValue(rnge_u);
            const value_len_i = try self.decodeConstrainedIntAper(1, @intCast(range_len));
            self.alignToByte();
            if (value_len_i < 1 or value_len_i > 8) return self.fail(error.ConstraintViolation);
            val = try self.readBits(@intCast(value_len_i * 8));
        }
        if (val > rnge_u) return self.fail(error.ConstraintViolation);
        return std.math.add(i64, lb, @intCast(val)) catch return self.fail(error.ConstraintViolation);
    }

    pub fn decodeExtensibleInt(self: *Decoder, min: i64, max: i64) Error!i64 {
        const ext = try self.decodeBoolean();
        if (ext) return self.decodeUnconstrainedInt();
        return self.decodeConstrainedInt(min, max);
    }

    pub fn decodeSemiConstrainedInt(self: *Decoder, lb: i64) Error!i64 {
        switch (self.encoding) {
            .uper => {
                const v = try self.decodeSemiConstrainedWholeNumber();
                return std.math.add(i64, lb, v) catch return self.fail(error.ConstraintViolation);
            },
            .aper => {
                self.alignToByte();
                const v = try self.decodeSemiConstrainedIntAper();
                return std.math.add(i64, lb, v) catch return self.fail(error.ConstraintViolation);
            },
        }
    }

    fn decodeSemiConstrainedWholeNumber(self: *Decoder) Error!i64 {
        const len_res = try self.decodeLengthDeterminant();
        if (len_res.fragmented) return self.fail(error.ConstraintViolation);
        return self.decodeNonNegativeBinaryInteger(try toUsize(len_res.len));
    }

    fn decodeSemiConstrainedIntAper(self: *Decoder) Error!i64 {
        self.alignToByte();
        return self.decodeSemiConstrainedWholeNumber();
    }

    fn decodeNonNegativeBinaryInteger(self: *Decoder, n_bytes: usize) Error!i64 {
        if (n_bytes < 1 or n_bytes > 8) return self.fail(error.ConstraintViolation);
        var value: u64 = 0;
        var i: usize = 0;
        while (i < n_bytes) : (i += 1) {
            const v = try self.readBits(8);
            value = (value << 8) | v;
        }
        if (value > std.math.maxInt(i64)) return self.fail(error.ConstraintViolation);
        return @intCast(value);
    }

    pub fn decodeUnconstrainedInt(self: *Decoder) Error!i64 {
        var buf: [8]u8 = undefined;
        var total: usize = 0;
        while (true) {
            if (self.encoding == .aper) self.alignToByte();
            const res = try self.decodeLengthDeterminant();
            if (res.len < 0) return self.fail(error.ConstraintViolation);
            const chunk: usize = std.math.cast(usize, res.len) orelse return self.fail(error.ConstraintViolation);
            if (chunk > buf.len - total) return self.fail(error.ConstraintViolation);
            var i: usize = 0;
            while (i < chunk) : (i += 1) {
                buf[total + i] = @intCast(try self.readBits(8));
            }
            total += chunk;
            if (!res.fragmented) break;
        }
        return decodeTwoComplement(buf[0..total]) catch return self.fail(error.ConstraintViolation);
    }

    pub fn decodeEnumerated(self: *Decoder, count: i64) Error!i64 {
        if (count <= 0) return self.fail(error.ConstraintViolation);
        return self.decodeConstrainedInt(0, count - 1);
    }

    pub fn decodeNormallySmallLength(self: *Decoder) Error!i64 {
        const flag = try self.readBit();
        if (flag == 0) {
            const v = try self.readBits(6);
            return @intCast(v);
        }
        if (self.encoding == .aper) {
            self.alignToByte();
            return self.decodeSemiConstrainedIntAper();
        }
        return self.decodeSemiConstrainedWholeNumber();
    }

    pub const LengthResult = struct {
        len: i64,
        fragmented: bool,
    };

    pub fn decodeLengthDeterminant(self: *Decoder) Error!LengthResult {
        const first = try self.readBit();
        if (first == 0) {
            const v = try self.readBits(7);
            return .{ .len = @intCast(v), .fragmented = false };
        }
        const second = try self.readBit();
        if (second == 0) {
            const v = try self.readBits(14);
            return .{ .len = @intCast(v), .fragmented = false };
        }
        const flag = try self.readBits(3);
        if (flag != 0) return self.fail(error.ConstraintViolation);
        const units = try self.readBits(3);
        if (units < 1 or units > 4) return self.fail(error.ConstraintViolation);
        return .{ .len = @intCast(units * 16384), .fragmented = true };
    }

    fn decodeLengthDeterminantAper(self: *Decoder) Error!LengthResult {
        self.alignToByte();
        return self.decodeLengthDeterminant();
    }

    pub fn decodeExtensionBitmapLength(self: *Decoder) Error!i64 {
        const flag = try self.readBit();
        if (flag == 0) {
            const n = try self.readBits(6);
            return @intCast(n + 1);
        }
        if (self.encoding == .aper) self.alignToByte();
        const res = try self.decodeLengthDeterminant();
        if (res.fragmented or res.len < 65) return self.fail(error.ConstraintViolation);
        return res.len;
    }

    fn validateOctetLength(self: *Decoder, length: i64, min_size: i64, max_size: i64) Error!void {
        if (min_size >= 0 and length < min_size) return self.fail(error.ConstraintViolation);
        if (max_size >= 0 and length > max_size) return self.fail(error.ConstraintViolation);
    }

    pub fn decodeOctetString(self: *Decoder, min_size: i64, max_size: i64) Error![]u8 {
        return switch (self.encoding) {
            .uper => self.decodeOctetStringUper(min_size, max_size),
            .aper => self.decodeOctetStringAper(min_size, max_size),
        };
    }

    fn decodeOctetStringUper(self: *Decoder, min_size: i64, max_size: i64) Error![]u8 {
        var length: i64 = min_size;
        if (min_size == max_size and min_size >= 0) {
            // fixed size
        } else if (max_size > 0 and max_size < 65536) {
            length = try self.decodeConstrainedInt(min_size, max_size);
        } else {
            var out = std.ArrayList(u8).empty;
            errdefer out.deinit(self.allocator);
            while (true) {
                const res = try self.decodeLengthDeterminant();
                if (res.len < 0) return self.fail(error.ConstraintViolation);
                const chunk = try self.readBytes(@intCast(res.len));
                defer self.allocator.free(chunk);
                out.appendSlice(self.allocator, chunk) catch return self.fail(error.OutOfMemory);
                if (!res.fragmented) {
                    return out.toOwnedSlice(self.allocator) catch return self.fail(error.OutOfMemory);
                }
            }
        }
        try self.validateOctetLength(length, min_size, max_size);
        return self.readBytes(try toUsize(length));
    }

    fn decodeOctetStringAper(self: *Decoder, min_size: i64, max_size: i64) Error![]u8 {
        var length: i64 = min_size;
        var align_flag = true;
        if (min_size == max_size and min_size >= 0) {
            align_flag = min_size > 2;
        } else if (max_size > 0 and max_size < 65536) {
            length = try self.decodeConstrainedIntAper(min_size, max_size);
        } else {
            var out = std.ArrayList(u8).empty;
            errdefer out.deinit(self.allocator);
            while (true) {
                const res = try self.decodeLengthDeterminantAper();
                if (res.len < 0) return self.fail(error.ConstraintViolation);
                const chunk = try self.readBytes(@intCast(res.len));
                defer self.allocator.free(chunk);
                out.appendSlice(self.allocator, chunk) catch return self.fail(error.OutOfMemory);
                if (!res.fragmented) {
                    return out.toOwnedSlice(self.allocator) catch return self.fail(error.OutOfMemory);
                }
            }
        }
        try self.validateOctetLength(length, min_size, max_size);
        if (align_flag) self.alignToByte();
        return self.readBytes(try toUsize(length));
    }

    pub fn decodeExtensibleOctetString(self: *Decoder, min_size: i64, max_size: i64) Error![]u8 {
        const ext = try self.decodeBoolean();
        if (ext) return self.decodeOctetString(0, -1);
        return self.decodeOctetString(min_size, max_size);
    }

    fn decodeBitStringContents(self: *Decoder, bit_len_in: i64) Error![]u8 {
        if (bit_len_in < 0) return self.fail(error.ConstraintViolation);
        const bit_len: usize = @intCast(bit_len_in);
        if (bit_len > self.remainingBits()) return self.fail(error.BufferUnderflow);
        const byte_len = (bit_len + 7) / 8;
        self.budget.checkAllocation(byte_len, 1) catch |e| return self.fail(e);
        const data_out = self.allocator.alloc(u8, byte_len) catch return self.fail(error.OutOfMemory);
        if (self.bit_pos % 8 == 0) {
            const start = self.bit_pos / 8;
            @memcpy(data_out, self.data[start .. start + byte_len]);
            self.bit_pos += bit_len;
            if (bit_len % 8 != 0 and data_out.len > 0) {
                const shift: u3 = @intCast(8 - (bit_len % 8));
                data_out[data_out.len - 1] &= (@as(u8, 0xff) << shift);
            }
            return data_out;
        }
        var i: usize = 0;
        while (i < byte_len) : (i += 1) {
            if (i == byte_len - 1 and bit_len % 8 != 0) {
                const n = bit_len % 8;
                const v = try self.readBits(n);
                data_out[i] = @intCast(v << @intCast(8 - n));
            } else {
                const v = try self.readBits(8);
                data_out[i] = @intCast(v);
            }
        }
        return data_out;
    }

    fn appendBits(self: *Decoder, out: *std.ArrayList(u8), dst_bits: usize, src: []const u8, src_bits: usize) Error!void {
        if (src_bits == 0) return;
        const total_bits = std.math.add(usize, dst_bits, src_bits) catch return self.fail(error.ConstraintViolation);
        const needed = (total_bits + 7) / 8;
        if (needed > out.items.len) {
            out.appendNTimes(self.allocator, 0, needed - out.items.len) catch return self.fail(error.OutOfMemory);
        }
        var i: usize = 0;
        while (i < src_bits) : (i += 1) {
            setBit(out.items, dst_bits + i, getBit(src, i));
        }
    }

    pub fn decodeBitString(self: *Decoder, min_bits: i64, max_bits: i64) Error!BitString {
        return switch (self.encoding) {
            .uper => self.decodeBitStringUper(min_bits, max_bits),
            .aper => self.decodeBitStringAper(min_bits, max_bits),
        };
    }

    fn decodeBitStringUper(self: *Decoder, min_bits: i64, max_bits: i64) Error!BitString {
        var bit_len: i64 = min_bits;
        if (min_bits == max_bits and min_bits >= 0) {
            // fixed
        } else if (max_bits > 0 and max_bits < 65536) {
            bit_len = try self.decodeConstrainedInt(min_bits, max_bits);
        } else {
            var out = std.ArrayList(u8).empty;
            errdefer out.deinit(self.allocator);
            var all_bits: usize = 0;
            while (true) {
                const res = try self.decodeLengthDeterminant();
                if (res.len < 0) return self.fail(error.ConstraintViolation);
                const chunk = try self.decodeBitStringContents(res.len);
                defer self.allocator.free(chunk);
                const bits_n: usize = @intCast(res.len);
                try self.appendBits(&out, all_bits, chunk, bits_n);
                all_bits += bits_n;
                if (!res.fragmented) {
                    const owned = out.toOwnedSlice(self.allocator) catch return self.fail(error.OutOfMemory);
                    return .{ .data = owned, .bit_len = all_bits };
                }
            }
        }
        if (min_bits >= 0 and bit_len < min_bits) return self.fail(error.ConstraintViolation);
        if (max_bits >= 0 and bit_len > max_bits) return self.fail(error.ConstraintViolation);
        const data_out = try self.decodeBitStringContents(bit_len);
        return .{ .data = data_out, .bit_len = @intCast(bit_len) };
    }

    fn decodeBitStringAper(self: *Decoder, min_bits: i64, max_bits: i64) Error!BitString {
        var bit_len: i64 = min_bits;
        if (min_bits == max_bits and min_bits >= 0) {
            if (bit_len > 16) self.alignToByte();
            const data_out = try self.decodeBitStringContents(bit_len);
            return .{ .data = data_out, .bit_len = @intCast(bit_len) };
        }
        if (max_bits > 0 and max_bits < 65536) {
            bit_len = try self.decodeConstrainedIntAper(min_bits, max_bits);
            self.alignToByte();
            const data_out = try self.decodeBitStringContents(bit_len);
            return .{ .data = data_out, .bit_len = @intCast(bit_len) };
        }
        var out = std.ArrayList(u8).empty;
        errdefer out.deinit(self.allocator);
        var all_bits: usize = 0;
        while (true) {
            const res = try self.decodeLengthDeterminantAper();
            if (res.len < 0) return self.fail(error.ConstraintViolation);
            if (res.len > 16) self.alignToByte();
            const chunk = try self.decodeBitStringContents(res.len);
            defer self.allocator.free(chunk);
            const bits_n: usize = @intCast(res.len);
            try self.appendBits(&out, all_bits, chunk, bits_n);
            all_bits += bits_n;
            if (!res.fragmented) {
                const owned = out.toOwnedSlice(self.allocator) catch return self.fail(error.OutOfMemory);
                return .{ .data = owned, .bit_len = all_bits };
            }
        }
    }

    pub fn decodeExtensibleBitString(self: *Decoder, min_bits: i64, max_bits: i64) Error!BitString {
        const ext = try self.decodeBoolean();
        if (ext) return self.decodeBitString(0, -1);
        return self.decodeBitString(min_bits, max_bits);
    }

    pub fn decodeRemainingBits(self: *Decoder) Error!BitString {
        const remaining = self.remainingBits();
        if (remaining == 0) return .{};
        const byte_len = (remaining + 7) / 8;
        self.budget.checkAllocation(byte_len, 1) catch |e| return self.fail(e);
        const raw = self.allocator.alloc(u8, byte_len) catch return self.fail(error.OutOfMemory);
        @memset(raw, 0);
        var i: usize = 0;
        while (i < remaining) : (i += 1) {
            const bit = try self.readBit();
            setBit(raw, i, bit);
        }
        return .{ .data = raw, .bit_len = remaining };
    }

    pub fn bitStringFromRange(self: *Decoder, start_bit: usize, end_bit: usize) Error!BitString {
        if (end_bit < start_bit) return self.fail(error.ConstraintViolation);
        const bit_len = end_bit - start_bit;
        if (bit_len == 0) return .{};
        if (end_bit > self.data.len * 8) return self.fail(error.BufferUnderflow);
        const byte_len = (bit_len + 7) / 8;
        self.budget.checkAllocation(byte_len, 1) catch |e| return self.fail(e);
        const raw = self.allocator.alloc(u8, byte_len) catch return self.fail(error.OutOfMemory);
        @memset(raw, 0);
        var i: usize = 0;
        while (i < bit_len) : (i += 1) {
            setBit(raw, i, getBit(self.data, start_bit + i));
        }
        return .{ .data = raw, .bit_len = bit_len };
    }
};
