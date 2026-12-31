package vm

import (
	"bytes"
	"testing"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/uint512"
	"github.com/theQRL/go-qrl/core/rawdb"
	"github.com/theQRL/go-qrl/core/state"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/params"
)

func TestMixedHashOpcodesAndPreimages(t *testing.T) {
	db, err := state.New(types.EmptyRootHash, state.NewDatabase(rawdb.NewMemoryDatabase()), nil)
	if err != nil {
		t.Fatal(err)
	}
	env := NewQRVM(BlockContext{}, TxContext{}, db, params.TestChainConfig, Config{EnablePreimageRecording: true})
	in := env.Interpreter()
	scope := &ScopeContext{Memory: NewMemory(), Stack: newstack()}
	defer scope.Memory.Free()
	defer returnStack(scope.Stack)
	input := []byte("abc")
	scope.Memory.Resize(WordBytes)
	scope.Memory.Set(7, 3, input)

	// Interleave legacy and FIPS 202 hashing on one interpreter. Check that
	// preimage recording uses the exact stack value, including zero padding.
	want := map[OpCode]common.Hash512{
		KECCAK256: common.HexToHash512("4e03657aea45a94fc7d47ba826c8d667c0d1e6e33a64a036ec44f58fa12d6c45"),
		KECCAK512: common.HexToHash512("18587dc2ea106b9a1563e32b3312421ca164c7f1f07bc922a9c83d77cea3a1e5d0c69910739025372dc14ac9642629379540c17e2a65b19d77aa511a9d00bb96"),
		SHA3_512:  common.HexToHash512("b751850b1a57168a5693cd924b6b096e08f621827444f70d884f5d0240d2712e10e116e9192af3c91a7ec57647e3934057340b4cf408d5a56592f8274eec53f0"),
	}
	var pc uint64
	for _, op := range []OpCode{KECCAK512, SHA3_512, KECCAK256, SHA3_512, KECCAK512} {
		scope.Stack.push(uint512.NewInt(3))
		scope.Stack.push(uint512.NewInt(7))
		if _, err := in.table[op].execute(&pc, in, scope); err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		word := scope.Stack.pop()
		if got := word.Bytes64(); got != want[op] {
			t.Fatalf("%s: got %x, want %x", op, got, want[op])
		}
		if got := db.Preimages()[want[op]]; !bytes.Equal(got, input) {
			t.Fatalf("%s: got preimage %x, want %x", op, got, input)
		}
	}
}
