const std = @import("std");
const Allocator = std.mem.Allocator;
const Alignment = std.mem.Alignment;

/// Allocator that serves small temporary allocations from a caller-provided
/// scratch buffer and falls back to a backing allocator when exhausted.
/// Used by `encodeInto` for nested open type / CONTAINING / extension-group
/// encoders so typical messages avoid heap allocation entirely.
pub const ScratchAllocator = struct {
    fixed: std.heap.FixedBufferAllocator,
    fallback: Allocator,
    start: usize,
    end: usize,

    pub fn init(buffer: []u8, fallback: Allocator) ScratchAllocator {
        const start = @intFromPtr(buffer.ptr);
        return .{
            .fixed = std.heap.FixedBufferAllocator.init(buffer),
            .fallback = fallback,
            .start = start,
            .end = start + buffer.len,
        };
    }

    pub fn allocator(self: *ScratchAllocator) Allocator {
        return .{
            .ptr = self,
            .vtable = &.{
                .alloc = alloc,
                .resize = resize,
                .remap = remap,
                .free = free,
            },
        };
    }

    fn inFixed(self: *const ScratchAllocator, memory: []u8) bool {
        if (memory.len == 0) return false;
        const p = @intFromPtr(memory.ptr);
        return p >= self.start and p < self.end;
    }

    fn alloc(ctx: *anyopaque, len: usize, alignment: Alignment, ret_addr: usize) ?[*]u8 {
        const self: *ScratchAllocator = @ptrCast(@alignCast(ctx));
        if (self.fixed.allocator().rawAlloc(len, alignment, ret_addr)) |ptr| return ptr;
        return self.fallback.rawAlloc(len, alignment, ret_addr);
    }

    fn resize(ctx: *anyopaque, memory: []u8, alignment: Alignment, new_len: usize, ret_addr: usize) bool {
        const self: *ScratchAllocator = @ptrCast(@alignCast(ctx));
        if (self.inFixed(memory)) return self.fixed.allocator().rawResize(memory, alignment, new_len, ret_addr);
        return self.fallback.rawResize(memory, alignment, new_len, ret_addr);
    }

    fn remap(ctx: *anyopaque, memory: []u8, alignment: Alignment, new_len: usize, ret_addr: usize) ?[*]u8 {
        const self: *ScratchAllocator = @ptrCast(@alignCast(ctx));
        if (self.inFixed(memory)) return self.fixed.allocator().rawRemap(memory, alignment, new_len, ret_addr);
        return self.fallback.rawRemap(memory, alignment, new_len, ret_addr);
    }

    fn free(ctx: *anyopaque, memory: []u8, alignment: Alignment, ret_addr: usize) void {
        const self: *ScratchAllocator = @ptrCast(@alignCast(ctx));
        if (self.inFixed(memory)) {
            self.fixed.allocator().rawFree(memory, alignment, ret_addr);
            return;
        }
        self.fallback.rawFree(memory, alignment, ret_addr);
    }
};
