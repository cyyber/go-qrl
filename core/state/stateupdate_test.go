package state

import (
	"bytes"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/rlp"
)

// TestEncodeSlot checks that encodeSlot returns the same bytes as the RLP
// encoder for storage values of different lengths.
func TestEncodeSlot(t *testing.T) {
	for _, size := range []int{0, 1, 2, 55, 56, 64} {
		for _, first := range []byte{0x01, 0x7f, 0x80, 0xff} {
			var value common.StorageValue64
			if size > 0 {
				value[len(value)-size] = first
			}
			var want []byte
			if size > 0 {
				want, _ = rlp.EncodeToBytes(common.TrimLeftZeroes(value[:]))
			}
			if got := encodeSlot(value); !bytes.Equal(got, want) {
				t.Errorf("size %d, first byte %#x: got %x, want %x", size, first, got, want)
			}
		}
	}
}
