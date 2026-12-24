// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package solc_errors

import (
	"bytes"
	"errors"
	"math/big"

	"github.com/theQRL/go-qrl/accounts/abi"
	"github.com/theQRL/go-qrl/accounts/abi/bind/v2"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/types"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = bytes.Equal
	_ = errors.New
	_ = big.NewInt
	_ = common.Big1
	_ = types.BloomLookup
	_ = abi.ConvertType
)

// CMetaData contains all meta data concerning the C contract.
var CMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"arg1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"arg2\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"arg3\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"arg4\",\"type\":\"bool\"}],\"name\":\"BadThing\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"arg1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"arg2\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"arg3\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"arg4\",\"type\":\"uint256\"}],\"name\":\"BadThing2\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Bar\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"Foo\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "39cc1825cbdead5ebbc7ea1e25d7a74d2fef7e138c114c839836fe45ffa1a8392f386c3b8414da4cd04e6e01e7f4aadb4866bff1852603af611362ff04",
	Bin: "0x61010060805234a015610010575fa0fd5b5061022ba061001e5f395ff3fe61010060805234a015610010575fa0fd5b5060043610610036575f356101e01ca0638df2f1271461003a57a063fd519b9314610044575b5fa0fd5b61004261004e565b005b61004c6100b3565b005b5f600160025f6080519f0a216075000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000a1526004016100aab4b3b2b1b061016d565b608051a0b103b0fd5b5f6001600260036080519ff60adbf1000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000a152600401610110b4b3b2b1b06101b1565b608051a0b103b0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b61014da1610119565ba2525050565b5fa11515b050b1b050565b610167a1610153565ba2525050565b5f610100a201b0506101815fa301a7610144565b61018e6040a301a6610144565b61019b6080a301a5610144565b6101a860c0a301a461015e565bb5b45050505050565b5f610100a201b0506101c55fa301a7610144565b6101d26040a301a6610144565b6101df6080a301a5610144565b6101ec60c0a301a4610144565bb5b4505050505056fea26469706673582212201dec5df5954b9a5b460ffafb64de5e1a07b5abe783e9c14647c50fd398f072b46468797063430004000033",
}

// C is an auto generated Go binding around a QRL contract.
type C struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *C) GetABI() abi.ABI {
	return c.abi
}

// NewC creates a new instance of C.
func NewC() *C {
	parsed, err := CMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &C{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *C) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBar is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd519b93.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Bar() pure returns()
func (c *C) PackBar() []byte {
	enc, err := c.abi.Pack("Bar")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBar is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfd519b93.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Bar() pure returns()
func (c *C) TryPackBar() ([]byte, error) {
	return c.abi.Pack("Bar")
}

// PackFoo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8df2f127.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Foo() pure returns()
func (c *C) PackFoo() []byte {
	enc, err := c.abi.Pack("Foo")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFoo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8df2f127.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Foo() pure returns()
func (c *C) TryPackFoo() ([]byte, error) {
	return c.abi.Pack("Foo")
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (c *C) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], c.abi.Errors["BadThing"].ID.Bytes()[:4]) {
		return c.UnpackBadThingError(raw[4:])
	}
	if bytes.Equal(raw[:4], c.abi.Errors["BadThing2"].ID.Bytes()[:4]) {
		return c.UnpackBadThing2Error(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// CBadThing represents a BadThing error raised by the C contract.
type CBadThing struct {
	Arg1 *big.Int
	Arg2 *big.Int
	Arg3 *big.Int
	Arg4 bool
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Hyperion: error BadThing(uint256 arg1, uint256 arg2, uint256 arg3, bool arg4)
func CBadThingErrorID() common.Hash512 {
	return common.HexToHash512("0x0a216075069038b009052f8ebf277615eb88ea2570da619d420248ee2977ae2ea7750e472ff23146e693937fe21fa2f8f49a7cd20aafa8f4d19877698828b218")
}

// UnpackBadThingError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Hyperion: error BadThing(uint256 arg1, uint256 arg2, uint256 arg3, bool arg4)
func (c *C) UnpackBadThingError(raw []byte) (*CBadThing, error) {
	out := new(CBadThing)
	if err := c.abi.UnpackIntoInterface(out, "BadThing", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// CBadThing2 represents a BadThing2 error raised by the C contract.
type CBadThing2 struct {
	Arg1 *big.Int
	Arg2 *big.Int
	Arg3 *big.Int
	Arg4 *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Hyperion: error BadThing2(uint256 arg1, uint256 arg2, uint256 arg3, uint256 arg4)
func CBadThing2ErrorID() common.Hash512 {
	return common.HexToHash512("0xf60adbf1d1f0d8be3ab5d7cd694386a8fbf8ebf3b8ffde2fc0e09aea884d50ffee3645c120ae8f8a29ac19880aaac4989c43930c9204fd4540242926659d2de0")
}

// UnpackBadThing2Error is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Hyperion: error BadThing2(uint256 arg1, uint256 arg2, uint256 arg3, uint256 arg4)
func (c *C) UnpackBadThing2Error(raw []byte) (*CBadThing2, error) {
	out := new(CBadThing2)
	if err := c.abi.UnpackIntoInterface(out, "BadThing2", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// C2MetaData contains all meta data concerning the C2 contract.
var C2MetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"arg1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"arg2\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"arg3\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"arg4\",\"type\":\"bool\"}],\"name\":\"BadThing\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Foo\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "edc9d2fb0a902e0f6d8329531260510b1f7ca842052b7ab8b2e8567197efe1d287b27be234391cef12e515da8f810c6baebacd95df3ed37689c35f3240",
	Bin: "0x61010060805234a015610010575fa0fd5b5061016ca061001e5f395ff3fe61010060805234a015610010575fa0fd5b506004361061002b575f356101e01ca0638df2f1271461002f575b5fa0fd5b610037610039565b005b5f600160025f6080519f0a216075000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000a152600401610095b4b3b2b1b06100f2565b608051a0b103b0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b6100d2a161009e565ba2525050565b5fa11515b050b1b050565b6100eca16100d8565ba2525050565b5f610100a201b0506101065fa301a76100c9565b6101136040a301a66100c9565b6101206080a301a56100c9565b61012d60c0a301a46100e3565bb5b4505050505056fea26469706673582212202240bca4f0d241fcc6e91e9763d975dbc1ed595d6692524a90e6a37557a1ff936468797063430004000033",
}

// C2 is an auto generated Go binding around a QRL contract.
type C2 struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *C2) GetABI() abi.ABI {
	return c.abi
}

// NewC2 creates a new instance of C2.
func NewC2() *C2 {
	parsed, err := C2MetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &C2{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *C2) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackFoo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8df2f127.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Foo() pure returns()
func (c2 *C2) PackFoo() []byte {
	enc, err := c2.abi.Pack("Foo")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFoo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8df2f127.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Foo() pure returns()
func (c2 *C2) TryPackFoo() ([]byte, error) {
	return c2.abi.Pack("Foo")
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (c2 *C2) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], c2.abi.Errors["BadThing"].ID.Bytes()[:4]) {
		return c2.UnpackBadThingError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// C2BadThing represents a BadThing error raised by the C2 contract.
type C2BadThing struct {
	Arg1 *big.Int
	Arg2 *big.Int
	Arg3 *big.Int
	Arg4 bool
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Hyperion: error BadThing(uint256 arg1, uint256 arg2, uint256 arg3, bool arg4)
func C2BadThingErrorID() common.Hash512 {
	return common.HexToHash512("0x0a216075069038b009052f8ebf277615eb88ea2570da619d420248ee2977ae2ea7750e472ff23146e693937fe21fa2f8f49a7cd20aafa8f4d19877698828b218")
}

// UnpackBadThingError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Hyperion: error BadThing(uint256 arg1, uint256 arg2, uint256 arg3, bool arg4)
func (c2 *C2) UnpackBadThingError(raw []byte) (*C2BadThing, error) {
	out := new(C2BadThing)
	if err := c2.abi.UnpackIntoInterface(out, "BadThing", raw); err != nil {
		return nil, err
	}
	return out, nil
}
