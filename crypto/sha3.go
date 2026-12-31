package crypto

import (
	"crypto/sha3"

	"github.com/theQRL/go-qrl/common"
)

// SHA3_512Hash hashes the concatenation of the inputs using FIPS 202 SHA3-512.
// Legacy Keccak-512 uses a different domain suffix and gives different digests.
func SHA3_512Hash(data ...[]byte) (out common.Hash512) {
	if len(data) == 1 {
		return sha3.Sum512(data[0])
	}
	h := sha3.New512()
	for _, part := range data {
		h.Write(part)
	}
	h.Sum(out[:0])
	return out
}

// SHA3_512 returns the SHA3-512 digest as a byte slice.
func SHA3_512(data ...[]byte) []byte {
	sum := SHA3_512Hash(data...)
	return sum[:]
}

// HashDataSHA3_512 resets and reuses a SHA3-512 state for a single input.
func HashDataSHA3_512(h *sha3.SHA3, input []byte) (out common.Hash512) {
	h.Reset()
	h.Write(input)
	h.Sum(out[:0])
	return out
}
