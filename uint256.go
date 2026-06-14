// SPDX-FileCopyrightText: © 2025-2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: Apache-2.0
// SPDX-FileContributor: Created by Jose Luis Tallon <jltallon@w-a-t.group>

package ulong

import (
	"unsafe"
)

type Uint256 struct {
	d uint64
	c uint64
	b uint64
	a uint64
}

func New256(a, b, c, d uint64) Uint256 {
	return Uint256{a, b, c, d}
}

// Little-endian conversion
func U256FromSlice(val [32]byte) (ret Uint256) {
	ret.d = *(*uint64)(unsafe.Pointer(&val[0]))
	ret.c = *(*uint64)(unsafe.Pointer(&val[8]))
	ret.b = *(*uint64)(unsafe.Pointer(&val[16]))
	ret.a = *(*uint64)(unsafe.Pointer(&val[24]))
	return
}

func U256toSlice(x Uint256) (ret [32]byte) {
	xd := *(*[8]byte)(unsafe.Pointer(&x.d))
	xc := *(*[8]byte)(unsafe.Pointer(&x.c))
	xb := *(*[8]byte)(unsafe.Pointer(&x.b))
	xa := *(*[8]byte)(unsafe.Pointer(&x.a))
	copy(ret[24:32], xa[:])
	copy(ret[16:24], xb[:])
	copy(ret[8:16], xc[:])
	copy(ret[0:8], xd[:])
	return
}

func (u Uint256) Bytes() []byte {
	buf := U256toSlice(u)
	return buf[:]
}

// From "net/netip": isZero reports whether u == 0.
//
// It's faster than u == (uint256{}) because the compiler will insert
// a branch for its eq algorithm's generated code.
func (u Uint256) isZero() bool {
	return 0 == (u.d | u.c | u.b | u.a)
}

func (u Uint256) Equal(x Uint256) bool {
	//return constantTimeCompare(*(*[]byte)(unsafe.Pointer(&u)), *(*[]byte)(unsafe.Pointer(&x)))
	return 0 == ctcUint256(u, x)
}
