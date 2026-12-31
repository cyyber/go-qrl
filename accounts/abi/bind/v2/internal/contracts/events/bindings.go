// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package events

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
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"name\":\"basic1\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bool\",\"name\":\"flag\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"name\":\"basic2\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"EmitMulti\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"EmitOne\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "39cc1825cbdead5ebbc7ea1e25d7a74d2fef7e138c114c839836fe45ffa1a8392f386c3b8414da4cd04e6e01e7f4aadb4866bff1852603af611362ff04",
	Bin: "0x61010060805234a015610010575fa0fd5b506102aaa061001e5f395ff3fe61010060805234a015610010575fa0fd5b5060043610610036575f356101e01ca0634c5ac1501461003a57a063932566c814610044575b5fa0fd5b61004261004e565b005b61004c6101a3565b005b60017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff169fb3f0248df566c073eac654d3a20305aa0266ad69c48a59bd12b78fc2f51dd7fb0bd9a9bf2f3a8db22705307c1e3e7dbc61778de5668a72bdc4a9b29a02e92cac60026080516100c2b1b061025b565b608051a0b103b0c260037fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff169fb3f0248df566c073eac654d3a20305aa0266ad69c48a59bd12b78fc2f51dd7fb0bd9a9bf2f3a8db22705307c1e3e7dbc61778de5668a72bdc4a9b29a02e92cac600460805161013eb1b061025b565b608051a0b103b0c25f15159f1fd58f28739939e3250386d3b24f28a39fc3fac38a6403b4d140d532ec3c58ae7e6a280a95f3c388b4fdbc94ce9378d8e616920e2ea5fdd5ea763cbefdacea8d6001608051610199b1b061025b565b608051a0b103b0c2565b60017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff169fb3f0248df566c073eac654d3a20305aa0266ad69c48a59bd12b78fc2f51dd7fb0bd9a9bf2f3a8db22705307c1e3e7dbc61778de5668a72bdc4a9b29a02e92cac6002608051610217b1b061025b565b608051a0b103b0c2565b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b610255a1610221565ba2525050565b5f6040a201b05061026e5fa301a461024c565bb2b1505056fea2646970667358221220a6f782aad3239c60edfc9454f1fb151704120ded9514b2f62c2c968aafb448856468797063430004000033",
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

// PackEmitMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4c5ac150.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function EmitMulti() returns()
func (c *C) PackEmitMulti() []byte {
	enc, err := c.abi.Pack("EmitMulti")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEmitMulti is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4c5ac150.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function EmitMulti() returns()
func (c *C) TryPackEmitMulti() ([]byte, error) {
	return c.abi.Pack("EmitMulti")
}

// PackEmitOne is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x932566c8.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function EmitOne() returns()
func (c *C) PackEmitOne() []byte {
	enc, err := c.abi.Pack("EmitOne")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackEmitOne is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x932566c8.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function EmitOne() returns()
func (c *C) TryPackEmitOne() ([]byte, error) {
	return c.abi.Pack("EmitOne")
}

// CBasic1 represents a basic1 event raised by the C contract.
type CBasic1 struct {
	Id   *big.Int
	Data *big.Int
	Raw  *types.Log // Blockchain specific contextual infos
}

const CBasic1EventName = "basic1"

// ContractEventName returns the user-defined event name.
func (CBasic1) ContractEventName() string {
	return CBasic1EventName
}

// UnpackBasic1Event is the Go binding that unpacks the event data emitted
// by contract.
//
// Hyperion: event basic1(uint256 indexed id, uint256 data)
func (c *C) UnpackBasic1Event(log *types.Log) (*CBasic1, error) {
	event := "basic1"
	if log.Topics[0] != common.Hash512ToLogTopic(c.abi.Events[event].ID) {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CBasic1)
	if len(log.Data) > 0 {
		if err := c.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range c.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// CBasic2 represents a basic2 event raised by the C contract.
type CBasic2 struct {
	Flag bool
	Data *big.Int
	Raw  *types.Log // Blockchain specific contextual infos
}

const CBasic2EventName = "basic2"

// ContractEventName returns the user-defined event name.
func (CBasic2) ContractEventName() string {
	return CBasic2EventName
}

// UnpackBasic2Event is the Go binding that unpacks the event data emitted
// by contract.
//
// Hyperion: event basic2(bool indexed flag, uint256 data)
func (c *C) UnpackBasic2Event(log *types.Log) (*CBasic2, error) {
	event := "basic2"
	if log.Topics[0] != common.Hash512ToLogTopic(c.abi.Events[event].ID) {
		return nil, errors.New("event signature mismatch")
	}
	out := new(CBasic2)
	if len(log.Data) > 0 {
		if err := c.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range c.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}
