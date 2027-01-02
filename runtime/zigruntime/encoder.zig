const std = @import("std");
const types = @import("types.zig");
const bit_util = @import("bit_util.zig");

const Allocator = types.Allocator;
const Encoding = types.Encoding;
const Diagnostic = types.Diagnostic;
const Error = types.Error;
const BitString = types.BitString;
const getBit = bit_util.getBit;
const bitLenU64 = bit_util.bitLenU64;
const byteLenForValue = bit_util.byteLenForValue;
const nextFragmentLen = bit_util.nextFragmentLen;
const twoComplementBytes = bit_util.twoComplementBytes;
const typeNameFromPath = bit_util.typeNameFromPath;

pub const Encoder = struct {
    encoding: Encoding,
    allocator: Allocator,
    data: std.ArrayList(u8) = .empty,
    fixed_buffer: ?[]u8 = null,
    bit_pos: usize = 0,
    diag: ?*Diagnostic = null,
    current_path: []const u8 = "",
    current_list_index: ?usize = null,
    ie_id: ?i64 = null,
    criticality: ?i64 = null,
    procedure_code: ?i64 = null,

    pub fn init(allocator: Allocator, encoding: Encoding, diag: ?*Diagnostic) Encoder {
        return .{
            .encoding = encoding,
            .allocator = allocator,
            .diag = diag,
        };
    }

    /// Create an encoder with a preallocated byte capacity hint.
    pub fn initCapacity(allocator: Allocator, encoding: Encoding, capacity: usize, diag: ?*Diagnostic) Encoder {
        var enc = Encoder.init(allocator, encoding, diag);
        enc.data.ensureTotalCapacity(allocator, capacity) catch {};
        return enc;
    }

    /// Create an encoder that writes directly into a caller-provided buffer.
    /// Temporary nested allocations use `allocator`.
    pub fn initBufferWithAllocator(buffer: []u8, encoding: Encoding, allocator: Allocator, diag: ?*Diagnostic) Encoder {
        return .{
            .encoding = encoding,
            .allocator = allocator,
            .fixed_buffer = buffer,
            .diag = diag,
        };
    }

    /// Create an encoder that writes directly into a caller-provided buffer.
    /// Nested temporary allocations fall back to the page allocator; prefer
    /// `initBufferWithAllocator` or `encodeInto` when allocation matters.
    pub fn initBuffer(buffer: []u8, encoding: Encoding, diag: ?*Diagnostic) Encoder {
        return initBufferWithAllocator(buffer, encoding, std.heap.page_allocator, diag);
    }

    /// Backward-compatible alias for `initBuffer`.
    pub fn initFixed(buffer: []u8, encoding: Encoding, diag: ?*Diagnostic) Encoder {
        return initBuffer(buffer, encoding, diag);
    }

    pub fn deinit(self: *Encoder) void {
        if (self.fixed_buffer == null) {
            self.data.deinit(self.allocator);
        }
        self.* = undefined;
    }

    /// Reset the encoder for another message, retaining allocated capacity.
    pub fn reset(self: *Encoder) void {
        self.data.clearRetainingCapacity();
        self.bit_pos = 0;
        self.current_path = "";
        self.current_list_index = null;
        self.ie_id = null;
        self.criticality = null;
        self.procedure_code = null;
    }

    /// Reserve room for at least `additional_bytes` more output bytes.
    pub fn ensureCapacity(self: *Encoder, additional_bytes: usize) Error!void {
        if (self.fixed_buffer) |fb| {
            const used = self.byteLen();
            if (additional_bytes > fb.len - @min(used, fb.len)) return self.fail(error.BufferOverflow);
            return;
        }
        self.data.ensureUnusedCapacity(self.allocator, additional_bytes) catch return self.fail(error.OutOfMemory);
    }

    pub fn bytes(self: *const Encoder) []const u8 {
        if (self.fixed_buffer) |fb| return fb[0..self.byteLen()];
        return self.data.items;
    }

    pub fn toOwnedSlice(self: *Encoder) Error![]u8 {
        if (self.fixed_buffer != null) {
            return self.fail(error.Unsupported);
        }
        return self.data.toOwnedSlice(self.allocator) catch return self.fail(error.OutOfMemory);
    }

    pub fn bitLen(self: *const Encoder) usize {
        return self.bit_pos;
    }

    pub fn byteLen(self: *const Encoder) usize {
        return (self.bit_pos + 7) / 8;
    }

    pub fn newChild(self: *Encoder) Encoder {
        return .{
            .encoding = self.encoding,
            .allocator = self.allocator,
            .diag = self.diag,
            .current_path = self.current_path,
            .current_list_index = self.current_list_index,
            .ie_id = self.ie_id,
            .criticality = self.criticality,
            .procedure_code = self.procedure_code,
        };
    }

    pub fn setPath(self: *Encoder, path: []const u8) void {
        self.current_path = path;
    }

    pub fn setIeContext(self: *Encoder, ie_id: ?i64, crit: ?i64) void {
        self.ie_id = ie_id;
        self.criticality = crit;
    }

    pub fn setProcedureContext(self: *Encoder, proc: ?i64, crit: ?i64) void {
        self.procedure_code = proc;
        self.criticality = crit;
    }

    pub fn fail(self: *Encoder, err: Error) Error {
        if (self.diag) |d| {
            if (!d.present) {
                d.present = true;
                d.direction = .encode;
                d.encoding = self.encoding;
                d.path = self.current_path;
                d.type_name = typeNameFromPath(self.current_path);
                d.list_index = self.current_list_index;
                d.ie_id = self.ie_id;
                d.criticality = self.criticality;
                d.procedure_code = self.procedure_code;
                d.bit_pos = self.bit_pos;
                d.remaining_bits = 0;
                d.code = err;
            }
        }
        return err;
    }

    fn ensureBits(self: *Encoder, extra_bits: usize) Error!void {
        const total_bits = std.math.add(usize, self.bit_pos, extra_bits) catch return self.fail(error.ConstraintViolation);
        const needed = (total_bits + 7) / 8;
        if (self.fixed_buffer) |fb| {
            if (needed > fb.len) return self.fail(error.BufferOverflow);
            const used = (self.bit_pos + 7) / 8;
            if (needed > used) @memset(fb[used..needed], 0);
            return;
        }
        if (needed > self.data.items.len) {
            const extra = needed - self.data.items.len;
            self.data.ensureUnusedCapacity(self.allocator, extra) catch return self.fail(error.OutOfMemory);
            self.data.appendNTimesAssumeCapacity(0, extra);
        }
    }

    pub fn writeBit(self: *Encoder, bit: u1) Error!void {
        try self.ensureBits(1);
        const byte_idx = self.bit_pos / 8;
        if (bit != 0) {
            const storage: []u8 = if (self.fixed_buffer) |fb| fb else self.data.items;
            const shift: u3 = @intCast(7 - (self.bit_pos % 8));
            storage[byte_idx] |= (@as(u8, 1) << shift);
        }
        self.bit_pos += 1;
    }

    pub fn writeBits(self: *Encoder, value: u64, n: usize) Error!void {
        if (n == 0) return;
        if (n > 64) return self.fail(error.ConstraintViolation);
        try self.ensureBits(n);
        const storage: []u8 = if (self.fixed_buffer) |fb| fb else self.data.items;
        var i: usize = 0;
        while (i < n) : (i += 1) {
            const bit_index = self.bit_pos + i;
            const src_shift: u6 = @intCast(n - 1 - i);
            if (((value >> src_shift) & 1) != 0) {
                const byte_idx = bit_index / 8;
                const shift: u3 = @intCast(7 - (bit_index % 8));
                storage[byte_idx] |= (@as(u8, 1) << shift);
            }
        }
        self.bit_pos += n;
    }

    pub fn writeBytes(self: *Encoder, bytes_in: []const u8) Error!void {
        if (bytes_in.len == 0) return;
        if (self.bit_pos % 8 == 0) {
            try self.ensureBits(bytes_in.len * 8);
            const start = self.bit_pos / 8;
            const storage: []u8 = if (self.fixed_buffer) |fb| fb else self.data.items;
            @memcpy(storage[start .. start + bytes_in.len], bytes_in);
            self.bit_pos += bytes_in.len * 8;
            return;
        }
        for (bytes_in) |bt| {
            try self.writeBits(bt, 8);
        }
    }

    pub fn alignToByte(self: *Encoder) void {
        const rem = self.bit_pos % 8;
        if (rem != 0) self.bit_pos += 8 - rem;
    }

    pub fn encodeNull(self: *Encoder) Error!void {
        _ = self;
    }

    pub fn encodeBoolean(self: *Encoder, v: bool) Error!void {
        try self.writeBit(if (v) 1 else 0);
    }

    pub fn encodeConstrainedInt(self: *Encoder, value: i64, min: i64, max: i64) Error!void {
        if (min > max) return self.fail(error.ConstraintViolation);
        if (value < min or value > max) return self.fail(error.ConstraintViolation);
        if (min == max) return;
        switch (self.encoding) {
            .uper => {
                const rnge = std.math.sub(i64, max, min) catch return self.fail(error.ConstraintViolation);
                const rnge_u: u64 = @intCast(rnge);
                const width = bitLenU64(rnge_u);
                const offset: u64 = @intCast(std.math.sub(i64, value, min) catch return self.fail(error.ConstraintViolation));
                try self.writeBits(offset, width);
            },
            .aper => try self.encodeConstrainedIntAper(value, min, max),
        }
    }

    fn encodeConstrainedIntAper(self: *Encoder, value: i64, lb: i64, ub: i64) Error!void {
        if (lb > ub) return self.fail(error.ConstraintViolation);
        if (value < lb or value > ub) return self.fail(error.ConstraintViolation);
        const rnge = std.math.sub(i64, ub, lb) catch return self.fail(error.ConstraintViolation);
        if (rnge == 0) return;
        const offset: u64 = @intCast(std.math.sub(i64, value, lb) catch return self.fail(error.ConstraintViolation));
        const rnge_u: u64 = @intCast(rnge);
        if (rnge_u <= 254) {
            const width = bitLenU64(rnge_u);
            try self.writeBits(offset, width);
        } else if (rnge_u == 255) {
            self.alignToByte();
            try self.writeBits(offset, 8);
        } else if (rnge_u <= 65535) {
            self.alignToByte();
            try self.writeBits(offset, 16);
        } else {
            const range_len = byteLenForValue(rnge_u);
            const value_len = byteLenForValue(offset);
            try self.encodeConstrainedIntAper(@intCast(value_len), 1, @intCast(range_len));
            self.alignToByte();
            if (value_len > 8) return self.fail(error.ConstraintViolation);
            try self.writeBits(offset, value_len * 8);
        }
    }

    pub fn encodeExtensibleInt(self: *Encoder, value: i64, min: i64, max: i64) Error!void {
        const ext = value < min or value > max;
        try self.encodeBoolean(ext);
        if (ext) {
            try self.encodeUnconstrainedInt(value);
        } else {
            try self.encodeConstrainedInt(value, min, max);
        }
    }

    pub fn encodeSemiConstrainedInt(self: *Encoder, value: i64, lb: i64) Error!void {
        if (value < lb) return self.fail(error.ConstraintViolation);
        const v = std.math.sub(i64, value, lb) catch return self.fail(error.ConstraintViolation);
        if (v < 0) return self.fail(error.ConstraintViolation);
        switch (self.encoding) {
            .uper => try self.encodeSemiConstrainedWholeNumber(v),
            .aper => {
                self.alignToByte();
                try self.encodeSemiConstrainedIntAper(v);
            },
        }
    }

    fn encodeSemiConstrainedWholeNumber(self: *Encoder, value: i64) Error!void {
        if (value < 0) return self.fail(error.ConstraintViolation);
        const u: u64 = @intCast(value);
        const n_bytes = byteLenForValue(u);
        try self.encodeLengthDeterminant(@intCast(n_bytes));
        var i: usize = n_bytes;
        while (i > 0) {
            i -= 1;
            try self.writeBits((u >> @intCast(i * 8)) & 0xff, 8);
        }
    }

    fn encodeSemiConstrainedIntAper(self: *Encoder, value: i64) Error!void {
        if (value < 0) return self.fail(error.ConstraintViolation);
        const u: u64 = @intCast(value);
        const n_bytes = byteLenForValue(u);
        self.alignToByte();
        try self.encodeLengthDeterminant(@intCast(n_bytes));
        var i: usize = n_bytes;
        while (i > 0) {
            i -= 1;
            try self.writeBits((u >> @intCast(i * 8)) & 0xff, 8);
        }
    }

    pub fn encodeUnconstrainedInt(self: *Encoder, value: i64) Error!void {
        var buf: [8]u8 = undefined;
        const data = twoComplementBytes(value, &buf);
        try self.encodeOctetString(data, 0, -1);
    }

    pub fn encodeEnumerated(self: *Encoder, index: i64, count: i64) Error!void {
        if (count <= 0 or index < 0 or index >= count) return self.fail(error.ConstraintViolation);
        try self.encodeConstrainedInt(index, 0, count - 1);
    }

    pub fn encodeNormallySmallLength(self: *Encoder, v: i64) Error!void {
        if (v < 0) return self.fail(error.ConstraintViolation);
        if (v < 64) {
            try self.writeBit(0);
            try self.writeBits(@intCast(v), 6);
            return;
        }
        try self.writeBit(1);
        if (self.encoding == .aper) {
            self.alignToByte();
            try self.encodeSemiConstrainedIntAper(v);
        } else {
            try self.encodeSemiConstrainedWholeNumber(v);
        }
    }

    pub fn encodeLengthDeterminant(self: *Encoder, length: i64) Error!void {
        if (length < 0) return self.fail(error.ConstraintViolation);
        const len: usize = @intCast(length);
        if (len < 128) {
            try self.writeBit(0);
            try self.writeBits(@intCast(len), 7);
            return;
        }
        if (len < 16384) {
            try self.writeBits(0b10, 2);
            try self.writeBits(@intCast(len), 14);
            return;
        }
        if (len > 16384 * 4) return self.fail(error.ConstraintViolation);
        const units = len / 16384;
        if (units < 1 or units > 4 or len != units * 16384) return self.fail(error.ConstraintViolation);
        try self.writeBits(0b11000, 5);
        try self.writeBits(@intCast(units), 3);
    }

    pub fn encodeExtensionBitmapLength(self: *Encoder, n: i64) Error!void {
        if (n < 1) return self.fail(error.ConstraintViolation);
        const nu: usize = @intCast(n);
        if (nu <= 64) {
            try self.writeBit(0);
            try self.writeBits(@intCast(nu - 1), 6);
            return;
        }
        try self.writeBit(1);
        if (self.encoding == .aper) self.alignToByte();
        try self.encodeLengthDeterminant(n);
    }

    fn validateOctetLength(self: *Encoder, length: i64, min_size: i64, max_size: i64) Error!void {
        if (min_size >= 0 and length < min_size) return self.fail(error.ConstraintViolation);
        if (max_size >= 0 and length > max_size) return self.fail(error.ConstraintViolation);
    }

    pub fn encodeOctetString(self: *Encoder, data_in: []const u8, min_size: i64, max_size: i64) Error!void {
        const length: i64 = @intCast(data_in.len);
        try self.validateOctetLength(length, min_size, max_size);
        switch (self.encoding) {
            .uper => try self.encodeOctetStringUper(data_in, min_size, max_size),
            .aper => try self.encodeOctetStringAper(data_in, min_size, max_size),
        }
    }

    fn encodeOctetStringUper(self: *Encoder, data_in: []const u8, min_size: i64, max_size: i64) Error!void {
        const length: i64 = @intCast(data_in.len);
        if (min_size == max_size and min_size >= 0) {
            try self.writeBytes(data_in);
            return;
        }
        if (max_size > 0 and max_size < 65536) {
            try self.encodeConstrainedInt(length, min_size, max_size);
            try self.writeBytes(data_in);
            return;
        }
        var remaining: usize = data_in.len;
        var offset: usize = 0;
        while (true) {
            const chunk = nextFragmentLen(remaining);
            try self.encodeLengthDeterminant(@intCast(chunk));
            try self.writeBytes(data_in[offset .. offset + chunk]);
            offset += chunk;
            remaining -= chunk;
            if (chunk < 16384) break;
        }
    }

    fn encodeOctetStringAper(self: *Encoder, data_in: []const u8, min_size: i64, max_size: i64) Error!void {
        const length: i64 = @intCast(data_in.len);
        if (min_size == max_size and min_size >= 0) {
            if (min_size > 2) self.alignToByte();
            try self.writeBytes(data_in);
            return;
        }
        if (max_size > 0 and max_size < 65536) {
            try self.encodeConstrainedIntAper(length, min_size, max_size);
            self.alignToByte();
            try self.writeBytes(data_in);
            return;
        }
        var remaining: usize = data_in.len;
        var offset: usize = 0;
        while (true) {
            const chunk = nextFragmentLen(remaining);
            self.alignToByte();
            try self.encodeLengthDeterminant(@intCast(chunk));
            try self.writeBytes(data_in[offset .. offset + chunk]);
            offset += chunk;
            remaining -= chunk;
            if (chunk < 16384) return;
        }
    }

    pub fn encodeExtensibleOctetString(self: *Encoder, data_in: []const u8, min_size: i64, max_size: i64) Error!void {
        const len_i: i64 = @intCast(data_in.len);
        const ext = len_i < min_size or (max_size >= 0 and len_i > max_size);
        try self.encodeBoolean(ext);
        if (ext) {
            try self.encodeOctetString(data_in, 0, -1);
        } else {
            try self.encodeOctetString(data_in, min_size, max_size);
        }
    }

    fn writeBitStringContents(self: *Encoder, data_in: []const u8, start_bit: usize, bit_len: usize) Error!void {
        var i: usize = 0;
        while (i < bit_len) : (i += 1) {
            try self.writeBit(getBit(data_in, start_bit + i));
        }
    }

    pub fn encodeBitString(self: *Encoder, data_in: []const u8, bit_length: i64, min_bits: i64, max_bits: i64) Error!void {
        if (bit_length < 0) return self.fail(error.ConstraintViolation);
        if (min_bits >= 0 and bit_length < min_bits) return self.fail(error.ConstraintViolation);
        if (max_bits >= 0 and bit_length > max_bits) return self.fail(error.ConstraintViolation);
        const bit_len: usize = @intCast(bit_length);
        switch (self.encoding) {
            .uper => try self.encodeBitStringUper(data_in, bit_len, min_bits, max_bits),
            .aper => try self.encodeBitStringAper(data_in, bit_len, min_bits, max_bits),
        }
    }

    fn encodeBitStringUper(self: *Encoder, data_in: []const u8, bit_len_in: usize, min_bits: i64, max_bits: i64) Error!void {
        var bit_len = bit_len_in;
        if (min_bits == max_bits and min_bits >= 0) {
            bit_len = @intCast(min_bits);
        } else if (max_bits > 0 and max_bits < 65536) {
            try self.encodeConstrainedInt(@intCast(bit_len), min_bits, max_bits);
        } else {
            var remaining = bit_len;
            var offset: usize = 0;
            while (true) {
                const chunk = nextFragmentLen(remaining);
                try self.encodeLengthDeterminant(@intCast(chunk));
                try self.writeBitStringContents(data_in, offset, chunk);
                offset += chunk;
                remaining -= chunk;
                if (chunk < 16384) return;
            }
        }
        try self.writeBitStringContents(data_in, 0, bit_len);
    }

    fn encodeBitStringAper(self: *Encoder, data_in: []const u8, bit_len_in: usize, min_bits: i64, max_bits: i64) Error!void {
        var bit_len = bit_len_in;
        if (min_bits == max_bits and min_bits >= 0) {
            bit_len = @intCast(min_bits);
            if (bit_len > 16) self.alignToByte();
            try self.writeBitStringContents(data_in, 0, bit_len);
            return;
        }
        if (max_bits > 0 and max_bits < 65536) {
            try self.encodeConstrainedIntAper(@intCast(bit_len), min_bits, max_bits);
            self.alignToByte();
            try self.writeBitStringContents(data_in, 0, bit_len);
            return;
        }
        var remaining = bit_len;
        var offset: usize = 0;
        while (true) {
            const chunk = nextFragmentLen(remaining);
            self.alignToByte();
            try self.encodeLengthDeterminant(@intCast(chunk));
            if (chunk > 16) self.alignToByte();
            try self.writeBitStringContents(data_in, offset, chunk);
            offset += chunk;
            remaining -= chunk;
            if (chunk < 16384) return;
        }
    }

    pub fn encodeExtensibleBitString(self: *Encoder, data_in: []const u8, bit_len: i64, min_bits: i64, max_bits: i64) Error!void {
        const out = bit_len < min_bits or (max_bits >= 0 and bit_len > max_bits);
        try self.encodeBoolean(out);
        if (out) {
            try self.encodeBitString(data_in, bit_len, 0, -1);
        } else {
            try self.encodeBitString(data_in, bit_len, min_bits, max_bits);
        }
    }

    pub fn writeBitStringRaw(self: *Encoder, bits: BitString) Error!void {
        var i: usize = 0;
        while (i < bits.bit_len) : (i += 1) {
            try self.writeBit(getBit(bits.data, i));
        }
    }
};
