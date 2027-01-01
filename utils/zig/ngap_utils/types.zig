const runtime = @import("zigruntime");

/// Common error set shared by the NGAP helper functions.
pub const Error = runtime.Error || error{
    InvalidInput,
    InvalidLength,
    InvalidHex,
    InvalidAddress,
};
