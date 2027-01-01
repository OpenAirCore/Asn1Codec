const std = @import("std");
const ngap = @import("ngap");
const types = @import("types.zig");
const Error = types.Error;

pub const IpAddressStrings = struct {
    ipv4: ?[]const u8 = null,
    ipv6: ?[]const u8 = null,
};

fn parseIpv4(text: []const u8) Error![4]u8 {
    const parsed = std.Io.net.Ip4Address.parse(text, 0) catch return error.InvalidAddress;
    return parsed.bytes;
}

fn parseIpv6(text: []const u8) Error![16]u8 {
    const parsed = std.Io.net.Ip6Address.parse(text, 0) catch return error.InvalidAddress;
    return parsed.bytes;
}

fn formatIpv4(allocator: std.mem.Allocator, bytes: [4]u8) Error![]u8 {
    return std.fmt.allocPrint(allocator, "{d}.{d}.{d}.{d}", .{ bytes[0], bytes[1], bytes[2], bytes[3] });
}

fn appendGroup(list: *std.ArrayList(u8), allocator: std.mem.Allocator, group: u16) Error!void {
    var buf: [8]u8 = undefined;
    const text = std.fmt.bufPrint(&buf, "{x}", .{group}) catch return error.InvalidInput;
    try list.appendSlice(allocator, text);
}

fn formatIpv6(allocator: std.mem.Allocator, bytes: [16]u8) Error![]u8 {
    var groups: [8]u16 = undefined;
    for (0..8) |i| {
        groups[i] = (@as(u16, bytes[i * 2]) << 8) | @as(u16, bytes[i * 2 + 1]);
    }

    var best_start: usize = 8;
    var best_len: usize = 0;
    var i: usize = 0;
    while (i < 8) {
        if (groups[i] == 0) {
            var j = i;
            while (j < 8 and groups[j] == 0) : (j += 1) {}
            if (j - i > best_len and j - i >= 2) {
                best_start = i;
                best_len = j - i;
            }
            i = j;
        } else {
            i += 1;
        }
    }

    var list: std.ArrayList(u8) = .empty;
    if (best_len >= 2) {
        var idx: usize = 0;
        while (idx < best_start) : (idx += 1) {
            if (idx > 0) try list.append(allocator, ':');
            try appendGroup(&list, allocator, groups[idx]);
        }
        try list.appendSlice(allocator, "::");
        idx = best_start + best_len;
        var first_after = true;
        while (idx < 8) : (idx += 1) {
            if (!first_after) try list.append(allocator, ':');
            try appendGroup(&list, allocator, groups[idx]);
            first_after = false;
        }
    } else {
        var idx: usize = 0;
        while (idx < 8) : (idx += 1) {
            if (idx > 0) try list.append(allocator, ':');
            try appendGroup(&list, allocator, groups[idx]);
        }
    }
    return list.toOwnedSlice(allocator);
}

/// Split an NGAP TransportLayerAddress BIT STRING into IPv4/IPv6 strings.
/// 32 bits = IPv4, 128 bits = IPv6, 160 bits = IPv4 followed by IPv6.
pub fn ipAddressToString(allocator: std.mem.Allocator, ip_addr: ngap.TransportLayerAddress) Error!IpAddressStrings {
    switch (ip_addr.bit_len) {
        32 => {
            if (ip_addr.data.len < 4) return error.InvalidLength;
            var bytes: [4]u8 = undefined;
            @memcpy(&bytes, ip_addr.data[0..4]);
            return .{ .ipv4 = try formatIpv4(allocator, bytes) };
        },
        128 => {
            if (ip_addr.data.len < 16) return error.InvalidLength;
            var bytes: [16]u8 = undefined;
            @memcpy(&bytes, ip_addr.data[0..16]);
            return .{ .ipv6 = try formatIpv6(allocator, bytes) };
        },
        160 => {
            if (ip_addr.data.len < 20) return error.InvalidLength;
            var v4: [4]u8 = undefined;
            @memcpy(&v4, ip_addr.data[0..4]);
            var v6: [16]u8 = undefined;
            @memcpy(&v6, ip_addr.data[4..20]);
            return .{
                .ipv4 = try formatIpv4(allocator, v4),
                .ipv6 = try formatIpv6(allocator, v6),
            };
        },
        else => return .{},
    }
}

/// Encode IPv4/IPv6 address strings as an NGAP TransportLayerAddress.
/// Empty strings mean the address family is absent; both empty returns an
/// empty BIT STRING.
pub fn ipAddressToNgap(allocator: std.mem.Allocator, ipv4_addr: []const u8, ipv6_addr: []const u8) Error!ngap.TransportLayerAddress {
    if (ipv4_addr.len == 0 and ipv6_addr.len == 0) return .{};

    if (ipv4_addr.len > 0 and ipv6_addr.len > 0) {
        const v4 = try parseIpv4(ipv4_addr);
        const v6 = try parseIpv6(ipv6_addr);
        const data = try allocator.alloc(u8, 20);
        @memcpy(data[0..4], &v4);
        @memcpy(data[4..20], &v6);
        return .{ .data = data, .bit_len = 160 };
    }
    if (ipv4_addr.len > 0) {
        const v4 = try parseIpv4(ipv4_addr);
        const data = try allocator.alloc(u8, 4);
        @memcpy(data, &v4);
        return .{ .data = data, .bit_len = 32 };
    }
    const v6 = try parseIpv6(ipv6_addr);
    const data = try allocator.alloc(u8, 16);
    @memcpy(data, &v6);
    return .{ .data = data, .bit_len = 128 };
}
