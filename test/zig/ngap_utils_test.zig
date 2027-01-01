const std = @import("std");
const ngap = @import("ngap");
const runtime = @import("zigruntime");
const utils = @import("ngap_utils");

fn hexBytes(allocator: std.mem.Allocator, text: []const u8) ![]u8 {
    const out = try allocator.alloc(u8, text.len / 2);
    for (0..out.len) |i| {
        const hi = if (text[i * 2] >= 'a') text[i * 2] - 'a' + 10 else text[i * 2] - '0';
        const lo = if (text[i * 2 + 1] >= 'a') text[i * 2 + 1] - 'a' + 10 else text[i * 2 + 1] - '0';
        out[i] = (hi << 4) | lo;
    }
    return out;
}

test "bit string helpers" {
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const a = arena.allocator();

    const cases = [_]struct { hex: []const u8, bits: usize, want_data: []const u8, want_hex: []const u8 }{
        .{ .hex = "a1b2c3", .bits = 24, .want_data = "a1b2c3", .want_hex = "a1b2c3" },
        .{ .hex = "a1b2c3d4", .bits = 32, .want_data = "a1b2c3d4", .want_hex = "a1b2c3d4" },
        .{ .hex = "123456", .bits = 22, .want_data = "123454", .want_hex = "123454" },
        .{ .hex = "fffffff", .bits = 28, .want_data = "fffffff0", .want_hex = "fffffff" },
        .{ .hex = "a1b2c", .bits = 18, .want_data = "a1b2c0", .want_hex = "a1b2c" },
        .{ .hex = "0A1B2", .bits = 18, .want_data = "0a1b00", .want_hex = "0a1b0" },
        .{ .hex = "0A1B2", .bits = 20, .want_data = "0a1b20", .want_hex = "0a1b2" },
        .{ .hex = "a1b2c3", .bits = 21, .want_data = "a1b2c0", .want_hex = "a1b2c0" },
    };
    for (cases) |tc| {
        const bs = try utils.hexToBitString(a, tc.hex, tc.bits);
        try std.testing.expectEqual(tc.bits, bs.bit_len);
        const want = try hexBytes(a, tc.want_data);
        try std.testing.expectEqualSlices(u8, want, bs.data);
        const text = try utils.bitStringToHex(a, bs);
        try std.testing.expectEqualStrings(tc.want_hex, text);
    }
    try std.testing.expectError(error.InvalidLength, utils.hexToBitString(a, "a1b2", 24));
    try std.testing.expectError(error.InvalidHex, utils.hexToBitString(a, "zz", 8));

    const gnb_cases = [_]struct { data: []const u8, bits: usize, want: []const u8 }{
        .{ .data = "a1b2c3d4", .bits = 32, .want = "a1b2c3d4" },
        .{ .data = "123454", .bits = 22, .want = "048d15" },
        .{ .data = "1a2b3c", .bits = 22, .want = "068acf" },
        .{ .data = "a1b2c0", .bits = 18, .want = "286cb" },
        .{ .data = "0a1b00", .bits = 18, .want = "0286c" },
        .{ .data = "a1b2c0", .bits = 21, .want = "143658" },
    };
    for (gnb_cases) |tc| {
        const bs = runtime.BitString{ .data = try hexBytes(a, tc.data), .bit_len = tc.bits };
        try std.testing.expectEqualStrings(tc.want, try utils.gnbIdBitStringToHex(a, bs));
    }

    const bytes = [_]u8{ 0xa1, 0xb2, 0xc3 };
    const bs = try utils.byteToBitString(&bytes, 24);
    try std.testing.expectEqual(@as(usize, 24), bs.bit_len);
    try std.testing.expectEqualStrings("a1b2c3", try utils.bitStringToHex(a, bs));
    try std.testing.expectError(error.InvalidLength, utils.byteToBitString(&bytes, 32));
}

test "amf id helpers" {
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const a = arena.allocator();
    const cases = [_]struct { id: []const u8, region: []const u8, set: []const u8, ptr: []const u8 }{
        .{ .id = "141234", .region = "14", .set = "1200", .ptr = "d0" },
        .{ .id = "010203", .region = "01", .set = "0200", .ptr = "0c" },
        .{ .id = "a1b2c3", .region = "a1", .set = "b2c0", .ptr = "0c" },
        .{ .id = "2f1100", .region = "2f", .set = "1100", .ptr = "00" },
        .{ .id = "deadbe", .region = "de", .set = "ad80", .ptr = "f8" },
        .{ .id = "000000", .region = "00", .set = "0000", .ptr = "00" },
        .{ .id = "8a30b1", .region = "8a", .set = "3080", .ptr = "c4" },
    };
    for (cases) |tc| {
        const bits = try utils.amfIdToNgap(a, tc.id);
        try std.testing.expectEqual(@as(usize, 8), bits.region_id.bit_len);
        try std.testing.expectEqualSlices(u8, try hexBytes(a, tc.region), bits.region_id.data);
        try std.testing.expectEqual(@as(usize, 10), bits.set_id.bit_len);
        try std.testing.expectEqualSlices(u8, try hexBytes(a, tc.set), bits.set_id.data);
        try std.testing.expectEqual(@as(usize, 6), bits.ptr_id.bit_len);
        try std.testing.expectEqualSlices(u8, try hexBytes(a, tc.ptr), bits.ptr_id.data);
        const back = try utils.amfIdToModels(a, bits.region_id, bits.set_id, bits.ptr_id);
        try std.testing.expectEqualStrings(tc.id, back);
    }
    try std.testing.expectError(error.InvalidInput, utils.amfIdToNgap(a, "1234"));
}

test "plmn helpers" {
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const a = arena.allocator();
    const cases = [_]struct { mcc: []const u8, mnc: []const u8, want: []const u8 }{
        .{ .mcc = "460", .mnc = "00", .want = "64f000" },
        .{ .mcc = "460", .mnc = "011", .want = "640011" },
        .{ .mcc = "310", .mnc = "150", .want = "131005" },
        .{ .mcc = "001", .mnc = "01", .want = "00f110" },
        .{ .mcc = "310", .mnc = "15", .want = "13f051" },
    };
    for (cases) |tc| {
        const plmn = try utils.plmnIdToNgap(a, .{ .mcc = tc.mcc, .mnc = tc.mnc });
        try std.testing.expectEqualSlices(u8, try hexBytes(a, tc.want), plmn);
        const model = try utils.plmnIdToModels(a, plmn);
        try std.testing.expectEqualStrings(tc.mcc, model.mcc);
        try std.testing.expectEqualStrings(tc.mnc, model.mnc);
    }
    try std.testing.expectError(error.InvalidInput, utils.plmnIdToNgap(a, .{ .mcc = "46", .mnc = "00" }));
    try std.testing.expectError(error.InvalidLength, utils.plmnIdToModels(a, &.{ 0x64, 0xf0 }));
}

test "snssai and allowed nssai helpers" {
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const a = arena.allocator();
    const snssai = try utils.snssaiToNgap(a, .{ .sst = 1, .sd = "010203" });
    try std.testing.expectEqualSlices(u8, &.{1}, snssai.sst);
    try std.testing.expect(snssai.sd != null);
    try std.testing.expectEqualSlices(u8, &.{ 1, 2, 3 }, snssai.sd.?);
    const model = try utils.snssaiToModels(a, snssai);
    try std.testing.expectEqual(@as(u8, 1), model.sst);
    try std.testing.expectEqualStrings("010203", model.sd);
    try std.testing.expectError(error.InvalidHex, utils.snssaiToNgap(a, .{ .sst = 1, .sd = "xyz" }));
    const no_sd = try utils.snssaiToNgap(a, .{ .sst = 1 });
    try std.testing.expect(no_sd.sd == null);

    const list = [_]utils.AllowedSnssai{
        .{ .allowed_snssai = .{ .sst = 1 } },
        .{ .allowed_snssai = null },
        .{ .allowed_snssai = .{ .sst = 2, .sd = "ffffff" } },
    };
    const ngap_list = try utils.allowedNssaiToNgap(a, &list);
    try std.testing.expectEqual(@as(usize, 2), ngap_list.len);
    try std.testing.expectEqual(@as(u8, 2), ngap_list[1].s_nssai.sst[0]);
    const back = try utils.allowedNssaiToModels(a, ngap_list);
    try std.testing.expectEqual(@as(usize, 2), back.len);
    try std.testing.expectEqual(@as(u8, 1), back[0].allowed_snssai.?.sst);
    try std.testing.expectEqualStrings("ffffff", back[1].allowed_snssai.?.sd);
}

test "tai port timestamp rat helpers" {
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const a = arena.allocator();

    const tai = try utils.taiToNgap(a, .{ .plmn_id = .{ .mcc = "460", .mnc = "00" }, .tac = "a1b2c3" });
    try std.testing.expectEqualSlices(u8, &.{ 0x64, 0xf0, 0x00 }, tai.plmn_identity);
    try std.testing.expectEqualSlices(u8, &.{ 0xa1, 0xb2, 0xc3 }, tai.tac);
    const tai_model = try utils.taiToModels(a, tai);
    try std.testing.expectEqualStrings("460", tai_model.plmn_id.?.mcc);
    try std.testing.expectEqualStrings("00", tai_model.plmn_id.?.mnc);
    try std.testing.expectEqualStrings("a1b2c3", tai_model.tac);

    const port = try utils.portNumberToNgap(a, 3800);
    try std.testing.expectEqualSlices(u8, &.{ 0x0e, 0xd8 }, port);
    try std.testing.expectEqual(@as(u16, 3800), try utils.portNumberToInt(port));
    var short_port = [_]u8{0};
    try std.testing.expectError(error.InvalidLength, utils.portNumberToInt(&short_port));

    const stamp = try utils.timeStampToNgap(a, -1);
    try std.testing.expectEqualSlices(u8, &.{ 0xff, 0xff, 0xff, 0xff }, stamp);
    try std.testing.expectEqual(@as(i32, -1), try utils.timeStampToInt32(stamp));
    try std.testing.expectEqual(@as(i32, 1234567890), try utils.timeStampToInt32(&.{ 0x49, 0x96, 0x02, 0xd2 }));

    const rat = utils.ratRestrictionInformationToNgap(.eutra);
    try std.testing.expectEqualSlices(u8, &.{0x80}, rat.data);
    try std.testing.expectEqual(@as(usize, 8), rat.bit_len);
    try std.testing.expectEqual(@as(usize, 0), utils.ratRestrictionInformationToNgap(.wlan).bit_len);
}

test "ip address helpers" {
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const a = arena.allocator();

    const v4 = try utils.ipAddressToNgap(a, "127.0.0.1", "");
    try std.testing.expectEqual(@as(usize, 32), v4.bit_len);
    try std.testing.expectEqualSlices(u8, &.{ 0x7f, 0, 0, 1 }, v4.data);
    const v4_str = try utils.ipAddressToString(a, v4);
    try std.testing.expectEqualStrings("127.0.0.1", v4_str.ipv4.?);
    try std.testing.expect(v4_str.ipv6 == null);

    const v6 = try utils.ipAddressToNgap(a, "", "2001:db8::1");
    try std.testing.expectEqual(@as(usize, 128), v6.bit_len);
    try std.testing.expectEqualSlices(u8, try hexBytes(a, "20010db8000000000000000000000001"), v6.data);
    const v6_str = try utils.ipAddressToString(a, v6);
    try std.testing.expectEqualStrings("2001:db8::1", v6_str.ipv6.?);

    const both = try utils.ipAddressToNgap(a, "1.2.3.4", "2001:db8:0:1:0:0:0:1");
    try std.testing.expectEqual(@as(usize, 160), both.bit_len);
    const both_str = try utils.ipAddressToString(a, both);
    try std.testing.expectEqualStrings("1.2.3.4", both_str.ipv4.?);
    try std.testing.expectEqualStrings("2001:db8:0:1::1", both_str.ipv6.?);

    try std.testing.expectEqual(@as(usize, 0), (try utils.ipAddressToNgap(a, "", "")).bit_len);
    try std.testing.expectError(error.InvalidAddress, utils.ipAddressToNgap(a, "999.1.1.1", ""));
}

test "ran id helpers" {
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const a = arena.allocator();

    const gnb = try utils.ranIdToNgap(a, .{
        .plmn_id = .{ .mcc = "460", .mnc = "11" },
        .gnb_id = .{ .bit_length = 22, .gnb_value = "123456" },
    });
    switch (gnb) {
        .global_gnb_id => |g| {
            try std.testing.expectEqualSlices(u8, try hexBytes(a, "64f011"), g.plmn_identity);
            switch (g.gnb_id) {
                .gnb_id => |bs| {
                    try std.testing.expectEqual(@as(usize, 22), bs.bit_len);
                    try std.testing.expectEqualSlices(u8, try hexBytes(a, "123454"), bs.data);
                },
                else => return error.TestUnexpectedResult,
            }
        },
        else => return error.TestUnexpectedResult,
    }
    const gnb_model = try utils.ranIdToModels(a, gnb);
    try std.testing.expectEqualStrings("460", gnb_model.plmn_id.?.mcc);
    try std.testing.expectEqual(@as(i32, 22), gnb_model.gnb_id.?.bit_length);
    try std.testing.expectEqualStrings("048d15", gnb_model.gnb_id.?.gnb_value);

    const ng_enb = try utils.ranIdToNgap(a, .{
        .plmn_id = .{ .mcc = "460", .mnc = "11" },
        .nge_nb_id = "SMacroNGeNB-0A1B2",
    });
    const ng_model = try utils.ranIdToModels(a, ng_enb);
    try std.testing.expectEqualStrings("SMacroNGeNB-0a1b2", ng_model.nge_nb_id);

    const n3 = try utils.ranIdToNgap(a, .{
        .plmn_id = .{ .mcc = "460", .mnc = "11" },
        .n3_iwf_id = "abcd",
    });
    const n3_model = try utils.ranIdToModels(a, n3);
    try std.testing.expectEqualStrings("abcd", n3_model.n3_iwf_id);

    const empty = try utils.ranIdToNgap(a, .{});
    try std.testing.expect(empty == .none);
}

test "trace data helpers" {
    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const a = arena.allocator();

    const input = utils.TraceData{
        .trace_ref = "46011-001122",
        .trace_depth = .medium,
        .interface_list = "04",
        .collection_entity_ipv4_addr = "10.11.12.13",
    };
    const activation = try utils.traceDataToNgap(a, input, "beef");
    try std.testing.expectEqualSlices(u8, try hexBytes(a, "64f011001122beef"), activation.ngran_trace_id);
    try std.testing.expectEqual(@as(usize, 8), activation.interfaces_to_trace.bit_len);
    try std.testing.expectEqualSlices(u8, &.{0x04}, activation.interfaces_to_trace.data);
    try std.testing.expectEqual(ngap.TraceDepthMedium, activation.trace_depth);
    try std.testing.expectEqual(@as(usize, 32), activation.trace_collection_entity_ip_address.bit_len);

    const back = try utils.traceDataToModels(a, activation);
    try std.testing.expectEqualStrings("46011-001122", back.trace_ref);
    try std.testing.expectEqualStrings("04", back.interface_list);
    try std.testing.expectEqual(utils.TraceDepth.medium, back.trace_depth);
    try std.testing.expectEqualStrings("10.11.12.13", back.collection_entity_ipv4_addr);

    try std.testing.expectError(error.InvalidLength, utils.traceDataToNgap(a, input, "beef0"));
    try std.testing.expectError(error.InvalidInput, utils.traceDataToNgap(a, .{ .trace_ref = "46011_001122" }, "beef"));
}

test "ue ambr and containing helpers" {
    try std.testing.expectEqual(@as(i64, 100_000_000), try utils.ueAmbrToInt64("100 Mbps"));
    try std.testing.expectEqual(@as(i64, 1_000_000_000), try utils.ueAmbrToInt64("1 Gbps"));
    try std.testing.expectEqual(@as(i64, 500_000), try utils.ueAmbrToInt64("0.5 Mbps"));
    try std.testing.expectEqual(@as(i64, 100), try utils.ueAmbrToInt64("100 XXX"));
    try std.testing.expectError(error.InvalidInput, utils.ueAmbrToInt64("abc Mbps"));
    try std.testing.expectError(error.InvalidInput, utils.ueAmbrToInt64("100"));

    var arena = std.heap.ArenaAllocator.init(std.testing.allocator);
    defer arena.deinit();
    const a = arena.allocator();
    var item: ngap.PDUSessionResourceSetupItemSUReq = .{};
    const raw = try a.dupe(u8, &.{ 0x01, 0x02, 0x03 });
    try utils.setContainingRaw(&item, raw);
    const got = (try utils.getContainingRaw(&item)).?;
    try std.testing.expectEqualSlices(u8, raw, got);
    try std.testing.expect(item.pdu_session_resource_setup_request_transfer == null);
    try std.testing.expectError(error.InvalidInput, utils.setContainingRaw(@as(?*ngap.PDUSessionResourceSetupItemSUReq, null), raw));
}
