package ulong

import (
	"testing"
	// "fmt"
)

func TestComparison(t *testing.T) {

	a := New128(0x2a0ea980fedcba98, 0x76543210)
	b := New128(0x2a0ea980fedcba98, 0x00000000)

	// fmt.Println(a.Equal(b))

	if !a.Equal(a) {
		t.Fail()
	}

	if b.Equal(a) {
		t.Fail()
	}
}
