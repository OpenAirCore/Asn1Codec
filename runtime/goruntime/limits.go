package goruntime

import (
	"errors"
	"fmt"
	"unsafe"
)

var ErrResourceLimit = errors.New("decode resource limit exceeded")

// DecodeLimits bounds allocations, collection sizes and nested generated decoders.
// Zero fields use conservative defaults. Set limits before decoding starts.
type DecodeLimits struct {
	MaxAllocatedBytes int64
	MaxElements       int64
	MaxDepth          int
}

type decodeBudget struct {
	limits    DecodeLimits
	allocated int64
	depth     int
}

// CheckSliceAllocation accounts for the actual Go element size.
func CheckSliceAllocation[T any](b *BitBuffer, count int64) error {
	return b.CheckAllocation(count, int64(unsafe.Sizeof(*new(T))))
}

func (b *BitBuffer) SetDecodeLimits(l DecodeLimits) {
	if l.MaxAllocatedBytes <= 0 {
		l.MaxAllocatedBytes = 64 << 20
	}
	if l.MaxElements <= 0 {
		l.MaxElements = 1 << 20
	}
	if l.MaxDepth <= 0 {
		l.MaxDepth = 128
	}
	b.budget = &decodeBudget{limits: l}
}

func (b *BitBuffer) decodeBudget() *decodeBudget {
	if b.budget == nil {
		b.SetDecodeLimits(DecodeLimits{})
	}
	return b.budget
}

// RemainingBits returns unread input bits, never a negative value.
func (b *BitBuffer) RemainingBits() int {
	n := len(b.data)*8 - b.bitPos
	if n < 0 {
		return 0
	}
	return n
}

// CheckAllocation must precede input-controlled make calls. The budget is shared
// by child open-type buffers and charges cumulative allocations, not just live data.
func (b *BitBuffer) CheckAllocation(count, elementBytes int64) error {
	q := b.decodeBudget()
	if count < 0 || elementBytes < 0 || uint64(count) > uint64(^uint(0)>>1) {
		b.setError(ErrConstraintViolation)
		return ErrConstraintViolation
	}
	remaining := q.limits.MaxAllocatedBytes - q.allocated
	if count > q.limits.MaxElements || (elementBytes > 0 && count > remaining/elementBytes) {
		e := fmt.Errorf("%w: allocation count=%d elementBytes=%d", ErrResourceLimit, count, elementBytes)
		b.setError(e)
		return e
	}
	q.allocated += count * elementBytes
	return nil
}

func (b *BitBuffer) EnterDecode() error {
	q := b.decodeBudget()
	if q.depth >= q.limits.MaxDepth {
		b.setError(ErrResourceLimit)
		return ErrResourceLimit
	}
	q.depth++
	return nil
}

func (b *BitBuffer) LeaveDecode() {
	q := b.decodeBudget()
	if q.depth > 0 {
		q.depth--
	}
}

// NewChildBuffer preserves the codec and the parent's decode budget.
func (b *BitBuffer) NewChildBuffer(data []byte) *BitBuffer {
	return &BitBuffer{data: data, codec: b.codec, budget: b.decodeBudget()}
}

func (b *BitBuffer) checkReadBytes(n int64) error {
	if n < 0 {
		b.setError(ErrConstraintViolation)
		return ErrConstraintViolation
	}
	if n > int64(b.RemainingBits()/8) {
		b.setError(ErrBufferUnderflow)
		return ErrBufferUnderflow
	}
	return b.CheckAllocation(n, 1)
}
