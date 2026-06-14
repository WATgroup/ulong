package ulong

import (
	"unsafe"
)

type Uint128 struct {
	hi uint64
	lo uint64
}

func New128(hi, lo uint64) Uint128 {
	return Uint128{hi, lo}
}

func U128FromSlice(val [16]byte) (ret Uint128) {
	ret.lo = *(*uint64)(unsafe.Pointer(&val[0]))
	ret.hi = *(*uint64)(unsafe.Pointer(&val[8]))
	return
}

func U128toSlice(x Uint128) (ret [16]byte) {

	xhi := *(*[8]byte)(unsafe.Pointer(&x.hi))
	xlo := *(*[8]byte)(unsafe.Pointer(&x.lo))
	copy(ret[:8], xhi[:])
	copy(ret[8:], xlo[:])
	return
}

func (u Uint128) Bytes() []byte {
	buf := U128toSlice(u)
	return buf[:]
}

// From "net/netip": isZero reports whether u == 0.
//
// It's faster than u == (uint128{}) because the compiler (as of Go
// 1.15/1.16b1) doesn't do this trick and instead inserts a branch in
// its eq alg's generated code.
func (u Uint128) isZero() bool {
	return u.hi|u.lo == 0
}

func (u Uint128) Equal(x Uint128) bool {
	//return constantTimeCompare(*(*[]byte)(unsafe.Pointer(&u)), *(*[]byte)(unsafe.Pointer(&x)))
	return 0 == ctcUint128(u, x)
}
