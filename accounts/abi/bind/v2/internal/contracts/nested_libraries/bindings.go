// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package nested_libraries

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

// C1MetaData contains all meta data concerning the C1 contract.
var C1MetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"v1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"v2\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"val\",\"type\":\"uint256\"}],\"name\":\"Do\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"res\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "b42951d6d0a1aa7dc0bdbbb7b41bf11b5df817e7a8460ee26fb87c8875d67184984088e90afa5bc0888f6db21b91c2f99eca44ab6c764241053ed91803",
	Bin: "0x61010060805234a015610010575fa0fd5b506080516104a43803a06104a4a339a1a101608052a101b0610032b1b0610092565b50506100d0565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610071a161003d565ba11461007b575fa0fd5b50565b5fa151b05061008ca1610068565bb2b15050565b5fa06080a3a50312156100a8576100a7610039565b5b5f6100b5a5a2a60161007e565bb2505060406100c6a5a2a60161007e565bb15050b250b2b050565b6103c7a06100dd5f395ff3fe61010060805234a015610010575fa0fd5b506004361061002b575f356101e01ca063e2ef73d91461002f575b5fa0fd5b6100496004a03603a101b0610044b1b0610242565b61005f565b608051610056b1b061027c565b608051a0b103b0f35b5f60019f__$06414904788a9d3a24cfd56af53849d38e2c738e8072c7c1cb3453ef1c6dca15351300c834d310bcd18cac5046a39c62c244e04453054521c6a07b185b$__63e2ef73d95f608051a263ffffffff166101e01ba1526004016100c6b1b06102a4565b6040608051a0a303a1a65af415a0156100e1573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a1101561010257a0a20336a2a501375b50a0a201a060805250a101b0610118b1b06102d1565b9f__$8fe369621dae9e123fd1697e1cb741b222959aaea27854e382cbd9921cca6cc7bb8e9902564d15a3c7c80ddd3dd3708af4bed2d2112c2ae7db2c23d469$__63e2ef73d9a5608051a263ffffffff166101e01ba15260040161017cb1b06102a4565b6040608051a0a303a1a65af415a015610197573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a110156101b857a0a20336a2a501375b50a0a201a060805250a101b06101ceb1b06102d1565b6101d8b1b061033e565b6101e2b1b061033e565bb050b1b050565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610221a16101ed565ba11461022b575fa0fd5b50565b5fa135b05061023ca1610218565bb2b15050565b5f6040a2a4031215610257576102566101e9565b5b5f610264a4a2a50161022e565bb15050b2b15050565b610276a16101ed565ba2525050565b5f6040a201b05061028f5fa301a461026d565bb2b15050565b61029ea16101ed565ba2525050565b5f6040a201b0506102b75fa301a4610295565bb2b15050565b5fa151b0506102cba1610218565bb2b15050565b5f6040a2a40312156102e6576102e56101e9565b5b5f6102f3a4a2a5016102bd565bb15050b2b15050565b5fa16101001bb050b1b050565b6103327f137f82bd000000000000000000000000000000000000000000000000000000006102fc565b5f52601160045260445ffd5b5f610348a26101ed565bb150610353a36101ed565bb250a2a201b0507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa1111561038b5761038a610309565b5bb2b1505056fea26469706673582212201324474b8ab8c49a23750d589064f4445a348637557e78957c25b6a698a1168e6468797063430004000033",
	Deps: []*bind.MetaData{
		&L1MetaData,
		&L4MetaData,
	},
}

// C1 is an auto generated Go binding around a QRL contract.
type C1 struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *C1) GetABI() abi.ABI {
	return c.abi
}

// NewC1 creates a new instance of C1.
func NewC1() *C1 {
	parsed, err := C1MetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &C1{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *C1) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Hyperion: constructor(uint256 v1, uint256 v2) returns()
func (c1 *C1) PackConstructor(v1 *big.Int, v2 *big.Int) []byte {
	enc, err := c1.abi.Pack("", v1, v2)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Do(uint256 val) pure returns(uint256 res)
func (c1 *C1) PackDo(val *big.Int) []byte {
	enc, err := c1.abi.Pack("Do", val)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Do(uint256 val) pure returns(uint256 res)
func (c1 *C1) TryPackDo(val *big.Int) ([]byte, error) {
	return c1.abi.Pack("Do", val)
}

// UnpackDo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2ef73d9.
//
// Hyperion: function Do(uint256 val) pure returns(uint256 res)
func (c1 *C1) UnpackDo(data []byte) (*big.Int, error) {
	out, err := c1.abi.Unpack("Do", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// C2MetaData contains all meta data concerning the C2 contract.
var C2MetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"v1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"v2\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"val\",\"type\":\"uint256\"}],\"name\":\"Do\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"res\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "edc9d2fb0a902e0f6d8329531260510b1f7ca842052b7ab8b2e8567197efe1d287b27be234391cef12e515da8f810c6baebacd95df3ed37689c35f3240",
	Bin: "0x61010060805234a015610010575fa0fd5b506080516104a43803a06104a4a339a1a101608052a101b0610032b1b0610092565b50506100d0565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610071a161003d565ba11461007b575fa0fd5b50565b5fa151b05061008ca1610068565bb2b15050565b5fa06080a3a50312156100a8576100a7610039565b5b5f6100b5a5a2a60161007e565bb2505060406100c6a5a2a60161007e565bb15050b250b2b050565b6103c7a06100dd5f395ff3fe61010060805234a015610010575fa0fd5b506004361061002b575f356101e01ca063e2ef73d91461002f575b5fa0fd5b6100496004a03603a101b0610044b1b0610242565b61005f565b608051610056b1b061027c565b608051a0b103b0f35b5f60019f__$06414904788a9d3a24cfd56af53849d38e2c738e8072c7c1cb3453ef1c6dca15351300c834d310bcd18cac5046a39c62c244e04453054521c6a07b185b$__63e2ef73d95f608051a263ffffffff166101e01ba1526004016100c6b1b06102a4565b6040608051a0a303a1a65af415a0156100e1573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a1101561010257a0a20336a2a501375b50a0a201a060805250a101b0610118b1b06102d1565b9f__$a750c4efc055053723ef0623d33792664983cc7f5f2035890db1cb23dd96aca494b54ee7ddb2eb1f2d6c2ebe38a090b28b6abeb6abd29a43dcb0775066$__63e2ef73d9a5608051a263ffffffff166101e01ba15260040161017cb1b06102a4565b6040608051a0a303a1a65af415a015610197573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a110156101b857a0a20336a2a501375b50a0a201a060805250a101b06101ceb1b06102d1565b6101d8b1b061033e565b6101e2b1b061033e565bb050b1b050565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610221a16101ed565ba11461022b575fa0fd5b50565b5fa135b05061023ca1610218565bb2b15050565b5f6040a2a4031215610257576102566101e9565b5b5f610264a4a2a50161022e565bb15050b2b15050565b610276a16101ed565ba2525050565b5f6040a201b05061028f5fa301a461026d565bb2b15050565b61029ea16101ed565ba2525050565b5f6040a201b0506102b75fa301a4610295565bb2b15050565b5fa151b0506102cba1610218565bb2b15050565b5f6040a2a40312156102e6576102e56101e9565b5b5f6102f3a4a2a5016102bd565bb15050b2b15050565b5fa16101001bb050b1b050565b6103327f137f82bd000000000000000000000000000000000000000000000000000000006102fc565b5f52601160045260445ffd5b5f610348a26101ed565bb150610353a36101ed565bb250a2a201b0507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa1111561038b5761038a610309565b5bb2b1505056fea26469706673582212208d15b5a77c480d27abc5354c97cb35375508e173c40dc757796f3bfde525a1946468797063430004000033",
	Deps: []*bind.MetaData{
		&L1MetaData,
		&L4bMetaData,
	},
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

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Hyperion: constructor(uint256 v1, uint256 v2) returns()
func (c2 *C2) PackConstructor(v1 *big.Int, v2 *big.Int) []byte {
	enc, err := c2.abi.Pack("", v1, v2)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Do(uint256 val) pure returns(uint256 res)
func (c2 *C2) PackDo(val *big.Int) []byte {
	enc, err := c2.abi.Pack("Do", val)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Do(uint256 val) pure returns(uint256 res)
func (c2 *C2) TryPackDo(val *big.Int) ([]byte, error) {
	return c2.abi.Pack("Do", val)
}

// UnpackDo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2ef73d9.
//
// Hyperion: function Do(uint256 val) pure returns(uint256 res)
func (c2 *C2) UnpackDo(data []byte) (*big.Int, error) {
	out, err := c2.abi.Unpack("Do", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// L1MetaData contains all meta data concerning the L1 contract.
var L1MetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"val\",\"type\":\"uint256\"}],\"name\":\"Do\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "06414904788a9d3a24cfd56af53849d38e2c738e8072c7c1cb3453ef1c6dca15351300c834d310bcd18cac5046a39c62c244e04453054521c6a07b185b",
	Bin: "0x61018261006e5fa2a2a239a0515f1a609f14610061579f137f82bd0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005f525f60045260445ffd5b30600152609fa153a2a1f3fe9f00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000301461010060805260043610610062575f356101e01ca063e2ef73d914610066575b5fa0fd5b6100806004a03603a101b061007bb1b06100f9565b610096565b60805161008db1b0610133565b608051a0b103b0f35b5f6001b050b1b050565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b6100d8a16100a4565ba1146100e2575fa0fd5b50565b5fa135b0506100f3a16100cf565bb2b15050565b5f6040a2a403121561010e5761010d6100a0565b5b5f61011ba4a2a5016100e5565bb15050b2b15050565b61012da16100a4565ba2525050565b5f6040a201b0506101465fa301a4610124565bb2b1505056fea26469706673582212202e028021702d64a534da2153f70cc0bd9ceed3bf97d48a735872110889ef4b396468797063430004000033",
}

// L1 is an auto generated Go binding around a QRL contract.
type L1 struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *L1) GetABI() abi.ABI {
	return c.abi
}

// NewL1 creates a new instance of L1.
func NewL1() *L1 {
	parsed, err := L1MetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &L1{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *L1) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l1 *L1) PackDo(val *big.Int) []byte {
	enc, err := l1.abi.Pack("Do", val)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l1 *L1) TryPackDo(val *big.Int) ([]byte, error) {
	return l1.abi.Pack("Do", val)
}

// UnpackDo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2ef73d9.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l1 *L1) UnpackDo(data []byte) (*big.Int, error) {
	out, err := l1.abi.Unpack("Do", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// L2MetaData contains all meta data concerning the L2 contract.
var L2MetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"val\",\"type\":\"uint256\"}],\"name\":\"Do\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "ffa91c38e7d93191aca7f8f4038783d4fc74ca1e7b64e95d82b22bd2140c33e44ef4a32016f685530c28380c5cd927c9e46c0315a1d15dc08f473ef8e2",
	Bin: "0x61031661006e5fa2a2a239a0515f1a609f14610061579f137f82bd0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005f525f60045260445ffd5b30600152609fa153a2a1f3fe9f00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000301461010060805260043610610062575f356101e01ca063e2ef73d914610066575b5fa0fd5b6100806004a03603a101b061007bb1b06101b9565b610096565b60805161008db1b06101f3565b608051a0b103b0f35b5f60019f__$06414904788a9d3a24cfd56af53849d38e2c738e8072c7c1cb3453ef1c6dca15351300c834d310bcd18cac5046a39c62c244e04453054521c6a07b185b$__63e2ef73d9a4608051a263ffffffff166101e01ba1526004016100fdb1b06101f3565b6040608051a0a303a1a65af415a015610118573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a1101561013957a0a20336a2a501375b50a0a201a060805250a101b061014fb1b0610220565b610159b1b061028d565bb050b1b050565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610198a1610164565ba1146101a2575fa0fd5b50565b5fa135b0506101b3a161018f565bb2b15050565b5f6040a2a40312156101ce576101cd610160565b5b5f6101dba4a2a5016101a5565bb15050b2b15050565b6101eda1610164565ba2525050565b5f6040a201b0506102065fa301a46101e4565bb2b15050565b5fa151b05061021aa161018f565bb2b15050565b5f6040a2a403121561023557610234610160565b5b5f610242a4a2a50161020c565bb15050b2b15050565b5fa16101001bb050b1b050565b6102817f137f82bd0000000000000000000000000000000000000000000000000000000061024b565b5f52601160045260445ffd5b5f610297a2610164565bb1506102a2a3610164565bb250a2a201b0507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa111156102da576102d9610258565b5bb2b1505056fea26469706673582212208d3ebbd386227c47f3dfa207636a20a09190dd6a008bfa7b70e7577585e14d9b6468797063430004000033",
	Deps: []*bind.MetaData{
		&L1MetaData,
	},
}

// L2 is an auto generated Go binding around a QRL contract.
type L2 struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *L2) GetABI() abi.ABI {
	return c.abi
}

// NewL2 creates a new instance of L2.
func NewL2() *L2 {
	parsed, err := L2MetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &L2{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *L2) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l2 *L2) PackDo(val *big.Int) []byte {
	enc, err := l2.abi.Pack("Do", val)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l2 *L2) TryPackDo(val *big.Int) ([]byte, error) {
	return l2.abi.Pack("Do", val)
}

// UnpackDo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2ef73d9.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l2 *L2) UnpackDo(data []byte) (*big.Int, error) {
	out, err := l2.abi.Unpack("Do", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// L2bMetaData contains all meta data concerning the L2b contract.
var L2bMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"val\",\"type\":\"uint256\"}],\"name\":\"Do\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "25dfd07456612393a2dd354b3de5efdffc380924dc7edb4c540854ef798ad381d19d31d62c5e0dc3ca3150113a50b2765785af7d03fbdcf0043373f02e",
	Bin: "0x61031661006e5fa2a2a239a0515f1a609f14610061579f137f82bd0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005f525f60045260445ffd5b30600152609fa153a2a1f3fe9f00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000301461010060805260043610610062575f356101e01ca063e2ef73d914610066575b5fa0fd5b6100806004a03603a101b061007bb1b06101b9565b610096565b60805161008db1b06101f3565b608051a0b103b0f35b5f60019f__$06414904788a9d3a24cfd56af53849d38e2c738e8072c7c1cb3453ef1c6dca15351300c834d310bcd18cac5046a39c62c244e04453054521c6a07b185b$__63e2ef73d9a4608051a263ffffffff166101e01ba1526004016100fdb1b06101f3565b6040608051a0a303a1a65af415a015610118573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a1101561013957a0a20336a2a501375b50a0a201a060805250a101b061014fb1b0610220565b610159b1b061028d565bb050b1b050565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610198a1610164565ba1146101a2575fa0fd5b50565b5fa135b0506101b3a161018f565bb2b15050565b5f6040a2a40312156101ce576101cd610160565b5b5f6101dba4a2a5016101a5565bb15050b2b15050565b6101eda1610164565ba2525050565b5f6040a201b0506102065fa301a46101e4565bb2b15050565b5fa151b05061021aa161018f565bb2b15050565b5f6040a2a403121561023557610234610160565b5b5f610242a4a2a50161020c565bb15050b2b15050565b5fa16101001bb050b1b050565b6102817f137f82bd0000000000000000000000000000000000000000000000000000000061024b565b5f52601160045260445ffd5b5f610297a2610164565bb1506102a2a3610164565bb250a2a201b0507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa111156102da576102d9610258565b5bb2b1505056fea264697066735822122039c3b44f9221cc161afa3462a5476fecad65dd35be856aaa6df9d8f11510560d6468797063430004000033",
	Deps: []*bind.MetaData{
		&L1MetaData,
	},
}

// L2b is an auto generated Go binding around a QRL contract.
type L2b struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *L2b) GetABI() abi.ABI {
	return c.abi
}

// NewL2b creates a new instance of L2b.
func NewL2b() *L2b {
	parsed, err := L2bMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &L2b{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *L2b) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l2b *L2b) PackDo(val *big.Int) []byte {
	enc, err := l2b.abi.Pack("Do", val)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l2b *L2b) TryPackDo(val *big.Int) ([]byte, error) {
	return l2b.abi.Pack("Do", val)
}

// UnpackDo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2ef73d9.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l2b *L2b) UnpackDo(data []byte) (*big.Int, error) {
	out, err := l2b.abi.Unpack("Do", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// L3MetaData contains all meta data concerning the L3 contract.
var L3MetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"val\",\"type\":\"uint256\"}],\"name\":\"Do\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "5f8ff986341c6ad24cb7b9ff38c3d61318a27db0b65c9ac7d679603d15cee8b7ed874b2e8215d464f8f9ea83c3c0fcd780dc69dafdf85939591d199df9",
	Bin: "0x61018261006e5fa2a2a239a0515f1a609f14610061579f137f82bd0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005f525f60045260445ffd5b30600152609fa153a2a1f3fe9f00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000301461010060805260043610610062575f356101e01ca063e2ef73d914610066575b5fa0fd5b6100806004a03603a101b061007bb1b06100f9565b610096565b60805161008db1b0610133565b608051a0b103b0f35b5f6001b050b1b050565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b6100d8a16100a4565ba1146100e2575fa0fd5b50565b5fa135b0506100f3a16100cf565bb2b15050565b5f6040a2a403121561010e5761010d6100a0565b5b5f61011ba4a2a5016100e5565bb15050b2b15050565b61012da16100a4565ba2525050565b5f6040a201b0506101465fa301a4610124565bb2b1505056fea264697066735822122082ce1395c1d4c76b362f80c2fee9d917f947a1543236838e8e8fdbdd5bd1d7336468797063430004000033",
}

// L3 is an auto generated Go binding around a QRL contract.
type L3 struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *L3) GetABI() abi.ABI {
	return c.abi
}

// NewL3 creates a new instance of L3.
func NewL3() *L3 {
	parsed, err := L3MetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &L3{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *L3) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l3 *L3) PackDo(val *big.Int) []byte {
	enc, err := l3.abi.Pack("Do", val)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l3 *L3) TryPackDo(val *big.Int) ([]byte, error) {
	return l3.abi.Pack("Do", val)
}

// UnpackDo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2ef73d9.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l3 *L3) UnpackDo(data []byte) (*big.Int, error) {
	out, err := l3.abi.Unpack("Do", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// L4MetaData contains all meta data concerning the L4 contract.
var L4MetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"val\",\"type\":\"uint256\"}],\"name\":\"Do\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "8fe369621dae9e123fd1697e1cb741b222959aaea27854e382cbd9921cca6cc7bb8e9902564d15a3c7c80ddd3dd3708af4bed2d2112c2ae7db2c23d469",
	Bin: "0x6103d661006e5fa2a2a239a0515f1a609f14610061579f137f82bd0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005f525f60045260445ffd5b30600152609fa153a2a1f3fe9f00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000301461010060805260043610610062575f356101e01ca063e2ef73d914610066575b5fa0fd5b6100806004a03603a101b061007bb1b0610279565b610096565b60805161008db1b06102b3565b608051a0b103b0f35b5f60019f__$5f8ff986341c6ad24cb7b9ff38c3d61318a27db0b65c9ac7d679603d15cee8b7ed874b2e8215d464f8f9ea83c3c0fcd780dc69dafdf85939591d199df9$__63e2ef73d9a4608051a263ffffffff166101e01ba1526004016100fdb1b06102b3565b6040608051a0a303a1a65af415a015610118573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a1101561013957a0a20336a2a501375b50a0a201a060805250a101b061014fb1b06102e0565b9f__$ffa91c38e7d93191aca7f8f4038783d4fc74ca1e7b64e95d82b22bd2140c33e44ef4a32016f685530c28380c5cd927c9e46c0315a1d15dc08f473ef8e2$__63e2ef73d9a5608051a263ffffffff166101e01ba1526004016101b3b1b06102b3565b6040608051a0a303a1a65af415a0156101ce573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a110156101ef57a0a20336a2a501375b50a0a201a060805250a101b0610205b1b06102e0565b61020fb1b061034d565b610219b1b061034d565bb050b1b050565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610258a1610224565ba114610262575fa0fd5b50565b5fa135b050610273a161024f565bb2b15050565b5f6040a2a403121561028e5761028d610220565b5b5f61029ba4a2a501610265565bb15050b2b15050565b6102ada1610224565ba2525050565b5f6040a201b0506102c65fa301a46102a4565bb2b15050565b5fa151b0506102daa161024f565bb2b15050565b5f6040a2a40312156102f5576102f4610220565b5b5f610302a4a2a5016102cc565bb15050b2b15050565b5fa16101001bb050b1b050565b6103417f137f82bd0000000000000000000000000000000000000000000000000000000061030b565b5f52601160045260445ffd5b5f610357a2610224565bb150610362a3610224565bb250a2a201b0507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa1111561039a57610399610318565b5bb2b1505056fea264697066735822122037761fe35e3bc43d5ab72bf76af008b01075af1bc968fc42144d165856586f8a6468797063430004000033",
	Deps: []*bind.MetaData{
		&L2MetaData,
		&L3MetaData,
	},
}

// L4 is an auto generated Go binding around a QRL contract.
type L4 struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *L4) GetABI() abi.ABI {
	return c.abi
}

// NewL4 creates a new instance of L4.
func NewL4() *L4 {
	parsed, err := L4MetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &L4{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *L4) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l4 *L4) PackDo(val *big.Int) []byte {
	enc, err := l4.abi.Pack("Do", val)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l4 *L4) TryPackDo(val *big.Int) ([]byte, error) {
	return l4.abi.Pack("Do", val)
}

// UnpackDo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2ef73d9.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l4 *L4) UnpackDo(data []byte) (*big.Int, error) {
	out, err := l4.abi.Unpack("Do", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// L4bMetaData contains all meta data concerning the L4b contract.
var L4bMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"val\",\"type\":\"uint256\"}],\"name\":\"Do\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "a750c4efc055053723ef0623d33792664983cc7f5f2035890db1cb23dd96aca494b54ee7ddb2eb1f2d6c2ebe38a090b28b6abeb6abd29a43dcb0775066",
	Bin: "0x61031661006e5fa2a2a239a0515f1a609f14610061579f137f82bd0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005f525f60045260445ffd5b30600152609fa153a2a1f3fe9f00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000301461010060805260043610610062575f356101e01ca063e2ef73d914610066575b5fa0fd5b6100806004a03603a101b061007bb1b06101b9565b610096565b60805161008db1b06101f3565b608051a0b103b0f35b5f60019f__$25dfd07456612393a2dd354b3de5efdffc380924dc7edb4c540854ef798ad381d19d31d62c5e0dc3ca3150113a50b2765785af7d03fbdcf0043373f02e$__63e2ef73d9a4608051a263ffffffff166101e01ba1526004016100fdb1b06101f3565b6040608051a0a303a1a65af415a015610118573d5fa03e3d5ffd5b505050506080513d603f01603f19163da1a1101561013957a0a20336a2a501375b50a0a201a060805250a101b061014fb1b0610220565b610159b1b061028d565bb050b1b050565b5fa0fd5b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610198a1610164565ba1146101a2575fa0fd5b50565b5fa135b0506101b3a161018f565bb2b15050565b5f6040a2a40312156101ce576101cd610160565b5b5f6101dba4a2a5016101a5565bb15050b2b15050565b6101eda1610164565ba2525050565b5f6040a201b0506102065fa301a46101e4565bb2b15050565b5fa151b05061021aa161018f565bb2b15050565b5f6040a2a403121561023557610234610160565b5b5f610242a4a2a50161020c565bb15050b2b15050565b5fa16101001bb050b1b050565b6102817f137f82bd0000000000000000000000000000000000000000000000000000000061024b565b5f52601160045260445ffd5b5f610297a2610164565bb1506102a2a3610164565bb250a2a201b0507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa111156102da576102d9610258565b5bb2b1505056fea2646970667358221220af51c998f20d9525a35c6610dd7de60eaac58cb9dc28feddc2805d0e8ccbf02c6468797063430004000033",
	Deps: []*bind.MetaData{
		&L2bMetaData,
	},
}

// L4b is an auto generated Go binding around a QRL contract.
type L4b struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *L4b) GetABI() abi.ABI {
	return c.abi
}

// NewL4b creates a new instance of L4b.
func NewL4b() *L4b {
	parsed, err := L4bMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &L4b{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *L4b) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l4b *L4b) PackDo(val *big.Int) []byte {
	enc, err := l4b.abi.Pack("Do", val)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe2ef73d9.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l4b *L4b) TryPackDo(val *big.Int) ([]byte, error) {
	return l4b.abi.Pack("Do", val)
}

// UnpackDo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe2ef73d9.
//
// Hyperion: function Do(uint256 val) pure returns(uint256)
func (l4b *L4b) UnpackDo(data []byte) (*big.Int, error) {
	out, err := l4b.abi.Unpack("Do", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
