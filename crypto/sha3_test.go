package crypto

import (
	"crypto/sha3"
	"testing"

	"github.com/theQRL/go-qrl/common"
)

func TestSHA3_512StateDigests(t *testing.T) {
	// Independent FIPS 202 SHA3-512 vectors, including the RLP empty-trie value.
	vectors := []struct{ input, digest string }{
		{"", "a69f73cca23a9ac5c8b567dc185a756e97c982164fe25859e0d1dcc1475c80a615b2123af1f5f94c11e3e9402c3ac558f500199d95b6d3e301758586281dcd26"},
		{"616263", "b751850b1a57168a5693cd924b6b096e08f621827444f70d884f5d0240d2712e10e116e9192af3c91a7ec57647e3934057340b4cf408d5a56592f8274eec53f0"},
		{"80", "312bccea364395a9fad7cb5692be7478d4606f2fd87689a353fba23fe4ad4688ad1f79e18dabe7402b03310dc574913e355a2bf5540e760e022981a9ebc72901"},
	}
	hasher := sha3.New512()
	for _, vector := range vectors {
		input, want := common.FromHex(vector.input), common.HexToHash512(vector.digest)
		if got := SHA3_512Hash(input[:len(input)/2], input[len(input)/2:]); got != want {
			t.Fatalf("hash(%s): %x, want %x", vector.input, got, want)
		}
		if got := common.BytesToHash512(SHA3_512(input)); got != want {
			t.Fatalf("single part (%s): %x, want %x", vector.input, got, want)
		}
		if got := HashDataSHA3_512(hasher, input); got != want {
			t.Fatalf("reused hasher(%s): %x, want %x", vector.input, got, want)
		}
	}
}
