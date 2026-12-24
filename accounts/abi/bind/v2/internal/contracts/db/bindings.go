// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package db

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

// DBStats is an auto generated low-level Go binding around an user-defined struct.
type DBStats struct {
	Gets    *big.Int
	Inserts *big.Int
	Mods    *big.Int
}

// DBMetaData contains all meta data concerning the DB contract.
var DBMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"key\",\"type\":\"uint512\"},{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"},{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"length\",\"type\":\"uint512\"}],\"name\":\"Insert\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint512\",\"name\":\"key\",\"type\":\"uint512\"},{\"indexed\":false,\"internalType\":\"uint512\",\"name\":\"value\",\"type\":\"uint512\"}],\"name\":\"KeyedInsert\",\"type\":\"event\"},{\"stateMutability\":\"nonpayable\",\"type\":\"fallback\"},{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"k\",\"type\":\"uint512\"}],\"name\":\"get\",\"outputs\":[{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNamedStatParams\",\"outputs\":[{\"internalType\":\"uint512\",\"name\":\"gets\",\"type\":\"uint512\"},{\"internalType\":\"uint512\",\"name\":\"inserts\",\"type\":\"uint512\"},{\"internalType\":\"uint512\",\"name\":\"mods\",\"type\":\"uint512\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStatParams\",\"outputs\":[{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"},{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"},{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStatsStruct\",\"outputs\":[{\"components\":[{\"internalType\":\"uint512\",\"name\":\"gets\",\"type\":\"uint512\"},{\"internalType\":\"uint512\",\"name\":\"inserts\",\"type\":\"uint512\"},{\"internalType\":\"uint512\",\"name\":\"mods\",\"type\":\"uint512\"}],\"internalType\":\"structDB.Stats\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint512\",\"name\":\"k\",\"type\":\"uint512\"},{\"internalType\":\"uint512\",\"name\":\"v\",\"type\":\"uint512\"}],\"name\":\"insert\",\"outputs\":[{\"internalType\":\"uint512\",\"name\":\"\",\"type\":\"uint512\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "ead996b961e507eda0865a303cc00849096a5745a10f81d7677090dc92918405b8e687cd295c98c72b698f0c0ce07ce881f6133cf2fc114e3d1472bf8e",
	Bin: "0x6101006080525fa05534a015610013575fa0fd5b50608051a060c001608052a05fa1526040015fa1526040015fa1525060035fa20151a15f01556040a20151a1600101556080a20151a160020155b0505061076da061005d5f395ff3fe6101006080526004361061004f575f356101e01ca063073c8016146100ef57a0631fd2802f1461011b57a063ccf513671461014557a063e5d8b8c71461018157a063eb76d6f0146101bd5761006c565b3661006c57345fa0a2a254610064b1b06104a8565bb25050a1b055005b34a015610077575fa0fd5b505f3660c0a2a2a0a0603f016040a0b10402604001608051b0a101608052a0b3b2b1b0a17fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff16a152604001a3a3a0a2a4375fa1a40152603f19603fa20116b050a0a301b250505050505050b050b15050a051b0604001f35b34a0156100fa575fa0fd5b506101036101e9565b608051610112b3b2b1b06104ea565b608051a0b103b0f35b34a015610126575fa0fd5b5061012f610208565b60805161013cb1b061056e565b608051a0b103b0f35b34a015610150575fa0fd5b5061016b6004a03603a101b0610166b1b06105b5565b61023f565b608051610178b1b06105f3565b608051a0b103b0f35b34a01561018c575fa0fd5b506101a76004a03603a101b06101a2b1b061060c565b6103ed565b6080516101b4b1b06105f3565b608051a0b103b0f35b34a0156101c8575fa0fd5b506101d1610420565b6080516101e0b3b2b1b06104ea565b608051a0b103b0f35b5fa05f60035f0154600360010154600360020154b250b250b250b0b1b2565b61021061043f565b6003608051a060c001608052b0a15fa20154a1526040016001a20154a1526040016002a20154a1525050b050b0565b5fa0a203610276576002a054b0507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff16b0506103e7565b5f60015fa5a152604001b0a1526040015f2154036102d3576002a3b0a06001a15401a0a255a0b150506001b003b05f5260405f21015fb0b1b0b1b0b1505560036001015fa154a0b2b1b06102c9b0610637565bb1b05055506102ee565b60036002015fa154a0b2b1b06102e8b0610637565bb1b05055505ba160015fa5a152604001b0a1526040015f21a1b055509ff179e13cedfd5c4bbe0be16ce4a4bf42abb366cabe90014598051080f815cd133476376166be73bd446019b2df34129963cea5d7ba7f4dbdaf95cc4e90fba2aea3a36002a054b05060805161035cb3b2b1b0610702565b608051a0b103b0c1a29f3724a02e3973fc0dc21f7db5326fac4d3e86163c703349f56b4f2915f6f767adc17d2fdc20c0fafbb1523de341de3c5481a54e77b7485ae643ed4fb33e858d90a36080516103b4b1b06105f3565b608051a0b103b0c26002a054b0507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff16b0505bb2b15050565b5f60035f015fa154a0b2b1b0610402b0610637565bb1b050555060015fa3a152604001b0a1526040015f2154b050b1b050565b5fa05f60035f0154600360010154600360020154b250b250b250b0b1b2565b608051a060c001608052a05fa1526040015fa1526040015fa15250b0565b5fa1b050b1b050565b5fa16101001bb050b1b050565b61049c7f137f82bd00000000000000000000000000000000000000000000000000000000610466565b5f52601160045260445ffd5b5f6104b2a261045d565bb1506104bda361045d565bb250a2a201b050a0a211156104d5576104d4610473565b5bb2b15050565b6104e4a161045d565ba2525050565b5f60c0a201b0506104fd5fa301a66104db565b61050a6040a301a56104db565b6105176080a301a46104db565bb4b350505050565b610528a161045d565ba2525050565b60c0a2015fa201516105425fa501a261051f565b506040a201516105556040a501a261051f565b506080a201516105686080a501a261051f565b50505050565b5f60c0a201b0506105815fa301a461052e565bb2b15050565b5fa0fd5b610594a161045d565ba11461059e575fa0fd5b50565b5fa135b0506105afa161058b565bb2b15050565b5fa06080a3a50312156105cb576105ca610587565b5b5f6105d8a5a2a6016105a1565bb2505060406105e9a5a2a6016105a1565bb15050b250b2b050565b5f6040a201b0506106065fa301a46104db565bb2b15050565b5f6040a2a403121561062157610620610587565b5b5f61062ea4a2a5016105a1565bb15050b2b15050565b5f610641a261045d565bb1509fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa20361069357610692610473565b5b6001a201b050b1b050565b5f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffa216b050b1b050565b5fa1b050b1b050565b5f6106ec6106e76106e2a461069e565b6106c9565b61045d565bb050b1b050565b6106fca16106d2565ba2525050565b5f60c0a201b0506107155fa301a66104db565b6107226040a301a56104db565b61072f6080a301a46106f3565bb4b35050505056fea2646970667358221220f419be668b1938d29341281f6213f209359521bc40cc891dc1c5545cd8d035fa6468797063430004000033",
}

// DB is an auto generated Go binding around a QRL contract.
type DB struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *DB) GetABI() abi.ABI {
	return c.abi
}

// NewDB creates a new instance of DB.
func NewDB() *DB {
	parsed, err := DBMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &DB{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *DB) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackGet is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe5d8b8c7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function get(uint512 k) returns(uint512)
func (dB *DB) PackGet(k *big.Int) []byte {
	enc, err := dB.abi.Pack("get", k)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGet is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe5d8b8c7.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function get(uint512 k) returns(uint512)
func (dB *DB) TryPackGet(k *big.Int) ([]byte, error) {
	return dB.abi.Pack("get", k)
}

// UnpackGet is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe5d8b8c7.
//
// Hyperion: function get(uint512 k) returns(uint512)
func (dB *DB) UnpackGet(data []byte) (*big.Int, error) {
	out, err := dB.abi.Unpack("get", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetNamedStatParams is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x073c8016.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function getNamedStatParams() view returns(uint512 gets, uint512 inserts, uint512 mods)
func (dB *DB) PackGetNamedStatParams() []byte {
	enc, err := dB.abi.Pack("getNamedStatParams")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNamedStatParams is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x073c8016.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function getNamedStatParams() view returns(uint512 gets, uint512 inserts, uint512 mods)
func (dB *DB) TryPackGetNamedStatParams() ([]byte, error) {
	return dB.abi.Pack("getNamedStatParams")
}

// GetNamedStatParamsOutput serves as a container for the return parameters of contract
// method GetNamedStatParams.
type GetNamedStatParamsOutput struct {
	Gets    *big.Int
	Inserts *big.Int
	Mods    *big.Int
}

// UnpackGetNamedStatParams is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x073c8016.
//
// Hyperion: function getNamedStatParams() view returns(uint512 gets, uint512 inserts, uint512 mods)
func (dB *DB) UnpackGetNamedStatParams(data []byte) (GetNamedStatParamsOutput, error) {
	out, err := dB.abi.Unpack("getNamedStatParams", data)
	outstruct := new(GetNamedStatParamsOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Gets = abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	outstruct.Inserts = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.Mods = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackGetStatParams is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeb76d6f0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function getStatParams() view returns(uint512, uint512, uint512)
func (dB *DB) PackGetStatParams() []byte {
	enc, err := dB.abi.Pack("getStatParams")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStatParams is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeb76d6f0.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function getStatParams() view returns(uint512, uint512, uint512)
func (dB *DB) TryPackGetStatParams() ([]byte, error) {
	return dB.abi.Pack("getStatParams")
}

// GetStatParamsOutput serves as a container for the return parameters of contract
// method GetStatParams.
type GetStatParamsOutput struct {
	Arg0 *big.Int
	Arg1 *big.Int
	Arg2 *big.Int
}

// UnpackGetStatParams is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xeb76d6f0.
//
// Hyperion: function getStatParams() view returns(uint512, uint512, uint512)
func (dB *DB) UnpackGetStatParams(data []byte) (GetStatParamsOutput, error) {
	out, err := dB.abi.Unpack("getStatParams", data)
	outstruct := new(GetStatParamsOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Arg0 = abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	outstruct.Arg1 = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.Arg2 = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackGetStatsStruct is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1fd2802f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function getStatsStruct() view returns((uint512,uint512,uint512))
func (dB *DB) PackGetStatsStruct() []byte {
	enc, err := dB.abi.Pack("getStatsStruct")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetStatsStruct is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1fd2802f.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function getStatsStruct() view returns((uint512,uint512,uint512))
func (dB *DB) TryPackGetStatsStruct() ([]byte, error) {
	return dB.abi.Pack("getStatsStruct")
}

// UnpackGetStatsStruct is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1fd2802f.
//
// Hyperion: function getStatsStruct() view returns((uint512,uint512,uint512))
func (dB *DB) UnpackGetStatsStruct(data []byte) (DBStats, error) {
	out, err := dB.abi.Unpack("getStatsStruct", data)
	if err != nil {
		return *new(DBStats), err
	}
	out0 := *abi.ConvertType(out[0], new(DBStats)).(*DBStats)
	return out0, nil
}

// PackInsert is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xccf51367.  This method will panic if any
// invalid/nil inputs are passed.
//
// Hyperion: function insert(uint512 k, uint512 v) returns(uint512)
func (dB *DB) PackInsert(k *big.Int, v *big.Int) []byte {
	enc, err := dB.abi.Pack("insert", k, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInsert is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xccf51367.  This method will return an error
// if any inputs are invalid/nil.
//
// Hyperion: function insert(uint512 k, uint512 v) returns(uint512)
func (dB *DB) TryPackInsert(k *big.Int, v *big.Int) ([]byte, error) {
	return dB.abi.Pack("insert", k, v)
}

// UnpackInsert is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xccf51367.
//
// Hyperion: function insert(uint512 k, uint512 v) returns(uint512)
func (dB *DB) UnpackInsert(data []byte) (*big.Int, error) {
	out, err := dB.abi.Unpack("insert", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// DBInsert represents a Insert event raised by the DB contract.
type DBInsert struct {
	Key    *big.Int
	Value  *big.Int
	Length *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const DBInsertEventName = "Insert"

// ContractEventName returns the user-defined event name.
func (DBInsert) ContractEventName() string {
	return DBInsertEventName
}

// UnpackInsertEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Hyperion: event Insert(uint512 key, uint512 value, uint512 length)
func (dB *DB) UnpackInsertEvent(log *types.Log) (*DBInsert, error) {
	event := "Insert"
	if log.Topics[0] != common.Hash512ToLogTopic(dB.abi.Events[event].ID) {
		return nil, errors.New("event signature mismatch")
	}
	out := new(DBInsert)
	if len(log.Data) > 0 {
		if err := dB.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range dB.abi.Events[event].Inputs {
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

// DBKeyedInsert represents a KeyedInsert event raised by the DB contract.
type DBKeyedInsert struct {
	Key   *big.Int
	Value *big.Int
	Raw   *types.Log // Blockchain specific contextual infos
}

const DBKeyedInsertEventName = "KeyedInsert"

// ContractEventName returns the user-defined event name.
func (DBKeyedInsert) ContractEventName() string {
	return DBKeyedInsertEventName
}

// UnpackKeyedInsertEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Hyperion: event KeyedInsert(uint512 indexed key, uint512 value)
func (dB *DB) UnpackKeyedInsertEvent(log *types.Log) (*DBKeyedInsert, error) {
	event := "KeyedInsert"
	if log.Topics[0] != common.Hash512ToLogTopic(dB.abi.Events[event].ID) {
		return nil, errors.New("event signature mismatch")
	}
	out := new(DBKeyedInsert)
	if len(log.Data) > 0 {
		if err := dB.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range dB.abi.Events[event].Inputs {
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
