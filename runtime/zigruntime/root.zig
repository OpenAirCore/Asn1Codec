//! Public facade for the Zig ASN.1 codec runtime.
//!
//! Implementation is split into focused modules:
//! - `types.zig`: errors, options, limits, diagnostics and BitString
//! - `bit_util.zig`: bit, fragment, two's-complement and path helpers
//! - `encoder.zig` / `decoder.zig`: UPER/APER encoding and decoding primitives
//! - `list.zig`: SEQUENCE OF helpers
//! - `api.zig`: allocation-owning top-level helpers

const types = @import("types.zig");

pub const Allocator = types.Allocator;
pub const Error = types.Error;
pub const Encoding = types.Encoding;
pub const Limits = types.Limits;
pub const DecodeOptions = types.DecodeOptions;
pub const EncodeOptions = types.EncodeOptions;
pub const DecodeBudget = types.DecodeBudget;
pub const Direction = types.Direction;
pub const Diagnostic = types.Diagnostic;
pub const UnsupportedValue = types.UnsupportedValue;
pub const unsupported = types.unsupported;
pub const ignore = types.ignore;
pub const BitString = types.BitString;
pub const ScratchAllocator = @import("scratch.zig").ScratchAllocator;
pub const hasDuplicateField = @import("validate.zig").hasDuplicateField;
pub const containsFieldValue = @import("validate.zig").containsFieldValue;
pub const validateAll = @import("validate.zig").validateAll;

pub const Encoder = @import("encoder.zig").Encoder;
pub const Decoder = @import("decoder.zig").Decoder;

pub const encodeList = @import("list.zig").encodeList;
pub const decodeList = @import("list.zig").decodeList;

pub const Decoded = @import("api.zig").Decoded;
pub const encodeAlloc = @import("api.zig").encodeAlloc;
pub const encodeInto = @import("api.zig").encodeInto;
pub const decodeOwned = @import("api.zig").decodeOwned;
pub const decodeWithArena = @import("api.zig").decodeWithArena;
pub const decodeOwnedWithArena = @import("api.zig").decodeOwnedWithArena;
pub const decodeWithAllocator = @import("api.zig").decodeWithAllocator;
pub const decodeInto = @import("api.zig").decodeInto;

test {
    _ = @import("tests.zig");
}
