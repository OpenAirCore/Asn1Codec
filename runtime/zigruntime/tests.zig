const std = @import("std");
const rt = @import("root.zig");

fn roundtrip(comptime enc_kind: rt.Encoding, comptime encodeFn: anytype, comptime decodeFn: anytype, min_len: usize) !void {
    _ = enc_kind;
    _ = encodeFn;
    _ = decodeFn;
    _ = min_len;
}

test "bit buffer read write and alignment" {
    var diag: rt.Diagnostic = .{};
    var enc = rt.Encoder.init(std.testing.allocator, .aper, &diag);
    defer enc.deinit();
    try enc.writeBit(1);
    enc.alignToByte();
    try enc.writeBits(0xABCD, 16);
    try std.testing.expectEqualSlices(u8, &.{ 0x80, 0xAB, 0xCD }, enc.bytes());
    var budget = rt.DecodeBudget.init(.{});
    var dec = rt.Decoder.init(std.testing.allocator, enc.bytes(), .aper, &budget, &diag);
    try std.testing.expectEqual(@as(u1, 1), try dec.readBit());
    dec.alignToByte();
    try std.testing.expectEqual(@as(u64, 0xABCD), try dec.readBits(16));
    dec.setPath("x");
}

test "underflow does not advance and records diagnostic" {
    var diag: rt.Diagnostic = .{};
    var budget = rt.DecodeBudget.init(.{});
    var dec = rt.Decoder.init(std.testing.allocator, &.{0xAB}, .uper, &budget, &diag);
    dec.setPath("Msg.field");
    try std.testing.expectError(error.BufferUnderflow, dec.readBits(16));
    try std.testing.expectEqual(@as(usize, 0), dec.bitLen());
    try std.testing.expect(diag.present);
    try std.testing.expectEqualStrings("Msg.field", diag.path);
    try std.testing.expectEqualStrings("Msg", diag.type_name);
    try std.testing.expectEqual(@as(?rt.Error, error.BufferUnderflow), diag.code);
    try std.testing.expectEqual(@as(usize, 8), diag.remaining_bits);
}

test "constrained integers both encodings" {
    const cases = [_]struct { v: i64, min: i64, max: i64 }{
        .{ .v = 42, .min = 1, .max = 100 },
        .{ .v = 0, .min = 0, .max = 0 },
        .{ .v = 255, .min = 0, .max = 255 },
        .{ .v = 1000, .min = 0, .max = 65535 },
        .{ .v = 123456, .min = 0, .max = 1000000 },
        .{ .v = 7, .min = 7, .max = 7 },
    };
    for ([_]rt.Encoding{ .uper, .aper }) |kind| {
        for (cases) |c| {
            var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
            defer arena.deinit();
            var diag: rt.Diagnostic = .{};
            var enc = rt.Encoder.init(arena.allocator(), kind, &diag);
            defer enc.deinit();
            try enc.encodeConstrainedInt(c.v, c.min, c.max);
            var budget = rt.DecodeBudget.init(.{});
            var dec = rt.Decoder.init(arena.allocator(), enc.bytes(), kind, &budget, &diag);
            try std.testing.expectEqual(c.v, try dec.decodeConstrainedInt(c.min, c.max));
        }
    }
}

test "semi constrained and unconstrained integers" {
    for ([_]rt.Encoding{ .uper, .aper }) |kind| {
        var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
        defer arena.deinit();
        var diag: rt.Diagnostic = .{};
        var enc = rt.Encoder.init(arena.allocator(), kind, &diag);
        defer enc.deinit();
        try enc.encodeSemiConstrainedInt(129, 10);
        try enc.encodeUnconstrainedInt(-1234567);
        var budget = rt.DecodeBudget.init(.{});
        var dec = rt.Decoder.init(arena.allocator(), enc.bytes(), kind, &budget, &diag);
        try std.testing.expectEqual(@as(i64, 129), try dec.decodeSemiConstrainedInt(10));
        try std.testing.expectEqual(@as(i64, -1234567), try dec.decodeUnconstrainedInt());
    }
}

test "octet strings encode decode" {
    for ([_]rt.Encoding{ .uper, .aper }) |kind| {
        const cases = [_]struct { data: []const u8, min: i64, max: i64 }{
            .{ .data = &.{}, .min = 0, .max = -1 },
            .{ .data = "hello", .min = 0, .max = 10 },
            .{ .data = "abcdef", .min = 6, .max = 6 },
            .{ .data = "xyz", .min = 1, .max = -1 },
        };
        for (cases) |c| {
            var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
            defer arena.deinit();
            var diag: rt.Diagnostic = .{};
            var enc = rt.Encoder.init(arena.allocator(), kind, &diag);
            defer enc.deinit();
            try enc.encodeOctetString(c.data, c.min, c.max);
            var budget = rt.DecodeBudget.init(.{});
            var dec = rt.Decoder.init(arena.allocator(), enc.bytes(), kind, &budget, &diag);
            const got = try dec.decodeOctetString(c.min, c.max);
            try std.testing.expectEqualSlices(u8, c.data, got);
        }
    }
}

test "bit strings and extensible bit strings" {
    for ([_]rt.Encoding{ .uper, .aper }) |kind| {
        const bits = rt.BitString{ .data = &.{ 0xAB, 0xC0 }, .bit_len = 12 };
        var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
        defer arena.deinit();
        var diag: rt.Diagnostic = .{};
        var enc = rt.Encoder.init(arena.allocator(), kind, &diag);
        defer enc.deinit();
        try enc.encodeBitString(bits.data, 12, 4, 16);
        try enc.encodeExtensibleBitString(bits.data, 12, 1, 8);
        var budget = rt.DecodeBudget.init(.{});
        var dec = rt.Decoder.init(arena.allocator(), enc.bytes(), kind, &budget, &diag);
        const got = try dec.decodeBitString(4, 16);
        try std.testing.expect(got.eql(bits));
        const got2 = try dec.decodeExtensibleBitString(1, 8);
        try std.testing.expect(got2.eql(bits));
    }
}

test "enumerated and normally small length and extension bitmap" {
    for ([_]rt.Encoding{ .uper, .aper }) |kind| {
        var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
        defer arena.deinit();
        var diag: rt.Diagnostic = .{};
        var enc = rt.Encoder.init(arena.allocator(), kind, &diag);
        defer enc.deinit();
        try enc.encodeEnumerated(2, 5);
        try enc.encodeNormallySmallLength(5);
        try enc.encodeNormallySmallLength(100);
        try enc.encodeExtensionBitmapLength(3);
        var budget = rt.DecodeBudget.init(.{});
        var dec = rt.Decoder.init(arena.allocator(), enc.bytes(), kind, &budget, &diag);
        try std.testing.expectEqual(@as(i64, 2), try dec.decodeEnumerated(5));
        try std.testing.expectEqual(@as(i64, 5), try dec.decodeNormallySmallLength());
        try std.testing.expectEqual(@as(i64, 100), try dec.decodeNormallySmallLength());
        try std.testing.expectEqual(@as(i64, 3), try dec.decodeExtensionBitmapLength());
    }
}

test "lists roundtrip and limits" {
    for ([_]rt.Encoding{ .uper, .aper }) |kind| {
        var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
        defer arena.deinit();
        var diag: rt.Diagnostic = .{};
        const vals = [_]i64{ 1, 2, 3, 4 };
        var enc = rt.Encoder.init(arena.allocator(), kind, &diag);
        defer enc.deinit();
        const Enc = struct {
            fn item(e: *rt.Encoder, v: *const i64) rt.Error!void {
                try e.encodeConstrainedInt(v.*, 0, 7);
            }
        };
        try rt.encodeList(&enc, i64, &vals, 1, 8, false, Enc.item);
        var budget = rt.DecodeBudget.init(.{});
        var dec = rt.Decoder.init(arena.allocator(), enc.bytes(), kind, &budget, &diag);
        const Dec = struct {
            fn item(d: *rt.Decoder) rt.Error!i64 {
                return try d.decodeConstrainedInt(0, 7);
            }
        };
        const got = try rt.decodeList(&dec, i64, 1, 8, false, Dec.item);
        try std.testing.expectEqualSlices(i64, &vals, got);
    }
    var budget = rt.DecodeBudget.init(.{ .max_elements = 3 });
    try std.testing.expectError(error.ResourceLimit, budget.checkAllocation(4, 1));
    var budget2 = rt.DecodeBudget.init(.{ .max_allocated_bytes = 4 });
    try std.testing.expectError(error.ResourceLimit, budget2.checkAllocation(5, 1));
    var depth_budget = rt.DecodeBudget.init(.{ .max_depth = 1 });
    try depth_budget.enter();
    try std.testing.expectError(error.ResourceLimit, depth_budget.enter());
    depth_budget.leave();
    try depth_budget.enter();
}

test "encodeAlloc and decodeOwned arena" {
    const Value = struct { x: i64 = 0 };
    const Fns = struct {
        fn encode(e: *rt.Encoder, v: *const Value) rt.Error!void {
            try e.encodeConstrainedInt(v.x, 0, 10);
        }
        fn decode(d: *rt.Decoder) rt.Error!Value {
            return .{ .x = try d.decodeConstrainedInt(0, 10) };
        }
        fn validate(v: *const Value) rt.Error!void {
            _ = v;
        }
    };
    var diag: rt.Diagnostic = .{};
    const v = Value{ .x = 7 };
    const bytes = try rt.encodeAlloc(Value, std.testing.allocator, .uper, &v, .{}, &diag, Fns.encode);
    defer std.testing.allocator.free(bytes);
    var decoded = try rt.decodeOwned(Value, std.testing.allocator, .uper, bytes, .{}, &diag, Fns.decode, Fns.validate);
    defer decoded.deinit();
    try std.testing.expectEqual(@as(i64, 7), decoded.value.x);
    try std.testing.expectError(error.ConstraintViolation, rt.encodeAlloc(Value, std.testing.allocator, .uper, &Value{ .x = 99 }, .{}, &diag, Fns.encode));
    try std.testing.expect(diag.present);
}

test "encodeInto initCapacity reset and buffer overflow" {
    const Value = struct { x: i64 = 0 };
    const Fns = struct {
        fn encode(e: *rt.Encoder, v: *const Value) rt.Error!void {
            try e.encodeConstrainedInt(v.x, 0, 10);
        }
        fn decode(d: *rt.Decoder) rt.Error!Value {
            return .{ .x = try d.decodeConstrainedInt(0, 10) };
        }
        fn validate(v: *const Value) rt.Error!void {
            _ = v;
        }
    };
    var diag: rt.Diagnostic = .{};
    const v = Value{ .x = 7 };
    var buf: [4]u8 = undefined;
    const n = try rt.encodeInto(Value, .uper, &v, &buf, .{}, &diag, Fns.encode);
    try std.testing.expectEqual(@as(usize, 1), n);
    try std.testing.expectEqual(@as(u8, 0x70), buf[0]);
    try std.testing.expectError(error.BufferOverflow, rt.encodeInto(Value, .uper, &Value{ .x = 7 }, buf[0..0], .{}, &diag, Fns.encode));

    var enc = rt.Encoder.initCapacity(std.testing.allocator, .uper, 64, &diag);
    defer enc.deinit();
    try Fns.encode(&enc, &v);
    try std.testing.expectEqualSlices(u8, buf[0..1], enc.bytes());
    enc.reset();
    try Fns.encode(&enc, &Value{ .x = 3 });
    try std.testing.expectEqual(@as(u8, 0x30), enc.bytes()[0]);
    try enc.ensureCapacity(32);
}

test "decodeWithArena decodeWithAllocator and strict options" {
    const Value = struct { x: i64 = 0 };
    const Fns = struct {
        fn encode(e: *rt.Encoder, v: *const Value) rt.Error!void {
            try e.encodeConstrainedInt(v.x, 0, 10);
        }
        fn decode(d: *rt.Decoder) rt.Error!Value {
            return .{ .x = try d.decodeConstrainedInt(0, 10) };
        }
        fn validate(v: *const Value) rt.Error!void {
            if (v.x > 5) return error.ConstraintViolation;
        }
    };
    var diag: rt.Diagnostic = .{};
    const bytes = try rt.encodeAlloc(Value, std.testing.allocator, .uper, &Value{ .x = 7 }, .{}, &diag, Fns.encode);
    defer std.testing.allocator.free(bytes);

    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const direct = try rt.decodeWithArena(Value, &arena, .uper, bytes, .{}, &diag, Fns.decode, Fns.validate);
    try std.testing.expectEqual(@as(i64, 7), direct.x);
    _ = arena.reset(.retain_capacity);
    const via_into = try rt.decodeWithAllocator(Value, arena.allocator(), .uper, bytes, .{}, &diag, Fns.decode, Fns.validate);
    try std.testing.expectEqual(@as(i64, 7), via_into.x);

    try std.testing.expectError(error.ConstraintViolation, rt.decodeWithArena(Value, &arena, .uper, bytes, .{ .validate_after_decode = true }, &diag, Fns.decode, Fns.validate));
    var trailing = [_]u8{ bytes[0], 0 };
    try std.testing.expectError(error.TrailingData, rt.decodeWithArena(Value, &arena, .uper, &trailing, .{ .require_full_input = true }, &diag, Fns.decode, Fns.validate));
}

test "bit writer and reader basics" {
    var buf: [16]u8 = undefined;
    _ = &buf;
    var diag: rt.Diagnostic = .{};
    var enc = rt.Encoder.init(std.testing.allocator, .uper, &diag);
    defer enc.deinit();
    try enc.writeBits(0b1011, 4);
    const bytes_out = enc.bytes();
    try std.testing.expectEqual(@as(usize, 1), bytes_out.len);
    try std.testing.expectEqual(@as(u8, 0xb0), bytes_out[0]);
    var budget = rt.DecodeBudget.init(.{});
    var dec = rt.Decoder.init(std.testing.allocator, bytes_out, .uper, &budget, &diag);
    const v = try dec.readBits(4);
    try std.testing.expectEqual(@as(u64, 0b1011), v);
}

test "constrained int roundtrip uper and aper" {
    const cases = [_]struct { v: i64, min: i64, max: i64 }{
        .{ .v = 42, .min = 1, .max = 100 },
        .{ .v = 0, .min = 0, .max = 0 },
        .{ .v = 255, .min = 0, .max = 255 },
        .{ .v = 1000, .min = 0, .max = 65535 },
        .{ .v = 123456, .min = 0, .max = 1000000 },
    };
    for ([_]rt.Encoding{ .uper, .aper }) |enc_kind| {
        for (cases) |c| {
            var diag: rt.Diagnostic = .{};
            var enc = rt.Encoder.init(std.testing.allocator, enc_kind, &diag);
            defer enc.deinit();
            try enc.encodeConstrainedInt(c.v, c.min, c.max);
            const bytes_out = enc.bytes();
            var budget = rt.DecodeBudget.init(.{});
            var dec = rt.Decoder.init(std.testing.allocator, bytes_out, enc_kind, &budget, &diag);
            const got = try dec.decodeConstrainedInt(c.min, c.max);
            try std.testing.expectEqual(c.v, got);
        }
    }
}

test "octet string and list roundtrip" {
    var diag: rt.Diagnostic = .{};
    var enc = rt.Encoder.init(std.testing.allocator, .aper, &diag);
    defer enc.deinit();
    const data = [_]u8{ 1, 2, 3, 4, 5 };
    try enc.encodeOctetString(&data, 0, 10);
    var budget = rt.DecodeBudget.init(.{});
    var dec = rt.Decoder.init(std.testing.allocator, enc.bytes(), .aper, &budget, &diag);
    const got = try dec.decodeOctetString(0, 10);
    defer std.testing.allocator.free(got);
    try std.testing.expectEqualSlices(u8, &data, got);
}

test "limits reject excessive element count" {
    var budget = rt.DecodeBudget.init(.{ .max_elements = 4 });
    try std.testing.expectError(error.ResourceLimit, budget.checkAllocation(5, 1));
    try budget.checkAllocation(4, 1);
}

test "scratch allocator and encodeInto options" {
    const Value = struct { x: i64 = 0 };
    const Fns = struct {
        fn encode(e: *rt.Encoder, v: *const Value) rt.Error!void {
            try e.encodeConstrainedInt(v.x, 0, 10);
        }
        fn decode(d: *rt.Decoder) rt.Error!Value {
            return .{ .x = try d.decodeConstrainedInt(0, 10) };
        }
        fn validate(v: *const Value) rt.Error!void {
            _ = v;
        }
    };
    var backing = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer backing.deinit();
    var scratch_buf: [64]u8 = undefined;
    var sa = rt.ScratchAllocator.init(&scratch_buf, backing.allocator());
    const small = try sa.allocator().alloc(u8, 16);
    try std.testing.expectEqual(@as(usize, 16), small.len);
    const large = try sa.allocator().alloc(u8, 128);
    try std.testing.expectEqual(@as(usize, 128), large.len);

    var diag: rt.Diagnostic = .{};
    var out: [16]u8 = undefined;
    const n = try rt.encodeInto(Value, .uper, &Value{ .x = 7 }, &out, .{ .initial_capacity = 8, .scratch_allocator = backing.allocator() }, &diag, Fns.encode);
    try std.testing.expectEqual(@as(usize, 1), n);
    var decoded = try rt.decodeOwned(Value, std.testing.allocator, .uper, out[0..n], .{ .require_zero_padding = true }, &diag, Fns.decode, Fns.validate);
    defer decoded.deinit();
    try std.testing.expectEqual(@as(i64, 7), decoded.value.x);
    var bad = out;
    bad[0] |= 0x01;
    try std.testing.expectError(error.TrailingData, rt.decodeOwned(Value, std.testing.allocator, .uper, bad[0..n], .{ .require_zero_padding = true }, &diag, Fns.decode, Fns.validate));

    var enc = rt.Encoder.initBuffer(&out, .uper, &diag);
    defer enc.deinit();
    try std.testing.expectError(error.Unsupported, enc.toOwnedSlice());
}

test "encodeInto nested encoder uses scratch allocator" {
    const Value = struct { x: i64 = 0 };
    const Fns = struct {
        fn encode(e: *rt.Encoder, v: *const Value) rt.Error!void {
            var child = e.newChild();
            defer child.deinit();
            try child.encodeConstrainedInt(v.x, 0, 10);
            try e.encodeOctetString(child.bytes(), 0, -1);
        }
        fn decode(d: *rt.Decoder) rt.Error!Value {
            const data = try d.decodeOctetString(0, -1);
            var child = d.child(data);
            return .{ .x = try child.decodeConstrainedInt(0, 10) };
        }
        fn validate(v: *const Value) rt.Error!void {
            _ = v;
        }
    };
    var diag: rt.Diagnostic = .{};
    var out: [16]u8 = undefined;
    const n = try rt.encodeInto(Value, .uper, &Value{ .x = 3 }, &out, .{}, &diag, Fns.encode);
    try std.testing.expect(n > 0);
    var decoded = try rt.decodeOwned(Value, std.testing.allocator, .uper, out[0..n], .{}, &diag, Fns.decode, Fns.validate);
    defer decoded.deinit();
    try std.testing.expectEqual(@as(i64, 3), decoded.value.x);
}

test "fragmented octet string and bitstring temporary buffers are freed" {
    var diag: rt.Diagnostic = .{};
    const data = try std.testing.allocator.alloc(u8, 16384);
    defer std.testing.allocator.free(data);
    @memset(data, 0x5a);
    var enc = rt.Encoder.init(std.testing.allocator, .uper, &diag);
    defer enc.deinit();
    try enc.encodeOctetString(data, 0, -1);
    var budget = rt.DecodeBudget.init(.{});
    var dec = rt.Decoder.init(std.testing.allocator, enc.bytes(), .uper, &budget, &diag);
    const got = try dec.decodeOctetString(0, -1);
    defer std.testing.allocator.free(got);
    try std.testing.expectEqualSlices(u8, data, got);

    const bits = try std.testing.allocator.alloc(u8, 2048);
    defer std.testing.allocator.free(bits);
    @memset(bits, 0xa5);
    var enc2 = rt.Encoder.init(std.testing.allocator, .uper, &diag);
    defer enc2.deinit();
    try enc2.encodeBitString(bits, 16384, 0, -1);
    var budget2 = rt.DecodeBudget.init(.{});
    var dec2 = rt.Decoder.init(std.testing.allocator, enc2.bytes(), .uper, &budget2, &diag);
    const got_bits = try dec2.decodeBitString(0, -1);
    defer std.testing.allocator.free(got_bits.data);
    try std.testing.expectEqual(@as(usize, 16384), got_bits.bit_len);
}
