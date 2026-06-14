// SPDX-FileCopyrightText: © 2025-2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: Apache-2.0
// SPDX-FileContributor: Created by Jose Luis Tallon <jltallon@w-a-t.group>

package ulong

import (
// "unsafe"
)

// ConstantTimeCompare returns 1 if the two slices are equal
func constantTimeCompare(a, b []byte) bool {
	if len(b) != len(a) {
		return false
	}
	var v byte              // =0
	for i := range len(a) { // go1.25+
		v |= (a[i] ^ b[i])
	}
	return (0 == v)
}

func ctcUint256(l, r Uint256) uint64 {

	s1 := l.d ^ r.d
	s2 := l.c ^ r.c
	s3 := l.b ^ r.b
	s4 := l.a ^ r.a

	return (s1 | s2 | s3 | s4)
}

func ctcUint128(lhs, rhs Uint128) uint64 {

	s1 := lhs.hi ^ rhs.hi
	s2 := lhs.lo ^ rhs.lo

	return (s1 | s2)
}
