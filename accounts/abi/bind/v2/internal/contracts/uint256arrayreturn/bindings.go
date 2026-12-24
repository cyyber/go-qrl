// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package uint256arrayreturn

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

// MyContractMetaData contains all meta data concerning the MyContract contract.
var MyContractMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"GetNums\",\"outputs\":[{\"internalType\":\"uint256[5]\",\"name\":\"\",\"type\":\"uint256[5]\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "deda8d6eb1fffa5e5aa6c97ee51bbf923caa74a4c918db4ea1c940266cc0b2da2c75b899b63bfdee853dd9e7e3b75f6e148cfcfac5f9101a4ffdd5ebc2",
	Bin: "0x61010060805234a015610010575fa0fd5b50610322a061001e5f395ff3fe61010060805234a015610010575fa0fd5b506004361061002b575f356101e01ca0634f1d9f461461002f575b5fa0fd5b61003761004d565b608051610044b1b06102d2565b608051a0b103b0f35b6100556101df565b5f608051a061014001608052a05f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff16a15260400160017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff16a15260400160027fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff16a15260400160037fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff16a15260400160047fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff16a15250b050a0b15050b0565b608051a061014001608052a06005b06040a202a036a337a0a201b15050b05050b0565b5f6005b050b1b050565b5fa1b050b2b15050565b5fa1b050b1b050565b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610253a161021f565ba2525050565b5f610264a3a361024a565b6040a301b050b2b15050565b5f6040a201b050b1b050565b610285a1610202565b61028fa1a461020c565bb25061029aa2610216565ba05f5ba3a110156102ca57a1516102b1a7a2610259565bb6506102bca3610270565bb250506001a101b05061029d565b505050505050565b5f610140a201b0506102e65fa301a461027c565bb2b1505056fea2646970667358221220837680a22cac6929088873dd0042b8dfa9394ddba650a08c2c2a701c95198fcc6468797063430004000033",
}

// MyContract is an auto generated Go binding around a QRL contract.
type MyContract struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *MyContract) GetABI() abi.ABI {
	return c.abi
}

// NewMyContract creates a new instance of MyContract.
func NewMyContract() *MyContract {
	parsed, err := MyContractMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &MyContract{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *MyContract) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackGetNums is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4f1d9f46.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function GetNums() pure returns(uint256[5])
func (myContract *MyContract) PackGetNums() []byte {
	enc, err := myContract.abi.Pack("GetNums")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNums is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4f1d9f46.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function GetNums() pure returns(uint256[5])
func (myContract *MyContract) TryPackGetNums() ([]byte, error) {
	return myContract.abi.Pack("GetNums")
}

// UnpackGetNums is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4f1d9f46.
//
// Hyperion: function GetNums() pure returns(uint256[5])
func (myContract *MyContract) UnpackGetNums(data []byte) ([5]*big.Int, error) {
	out, err := myContract.abi.Unpack("GetNums", data)
	if err != nil {
		return *new([5]*big.Int), err
	}
	out0 := *abi.ConvertType(out[0], new([5]*big.Int)).(*[5]*big.Int)
	return out0, nil
}
