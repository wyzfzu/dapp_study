// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package mycounter

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// MycounterMetaData contains all meta data concerning the Mycounter contract.
var MycounterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"count\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"increaseCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x6080604052348015600e575f5ffd5b506101728061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c806306661abd14610038578063abd1b73d14610056575b5f5ffd5b610040610074565b60405161004d91906100af565b60405180910390f35b61005e610079565b60405161006b91906100af565b60405180910390f35b5f5481565b5f5f5f81548092919061008b906100f5565b91905055505f54905090565b5f819050919050565b6100a981610097565b82525050565b5f6020820190506100c25f8301846100a0565b92915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f6100ff82610097565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203610131576101306100c8565b5b60018201905091905056fea264697066735822122020c0b1491d37fa3134e3b109db5a1116641eb249b952468ef7d4dfa85d7b3f7764736f6c63430008210033",
}

// MycounterABI is the input ABI used to generate the binding from.
// Deprecated: Use MycounterMetaData.ABI instead.
var MycounterABI = MycounterMetaData.ABI

// MycounterBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use MycounterMetaData.Bin instead.
var MycounterBin = MycounterMetaData.Bin

// DeployMycounter deploys a new Ethereum contract, binding an instance of Mycounter to it.
func DeployMycounter(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Mycounter, error) {
	parsed, err := MycounterMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(MycounterBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Mycounter{MycounterCaller: MycounterCaller{contract: contract}, MycounterTransactor: MycounterTransactor{contract: contract}, MycounterFilterer: MycounterFilterer{contract: contract}}, nil
}

// Mycounter is an auto generated Go binding around an Ethereum contract.
type Mycounter struct {
	MycounterCaller     // Read-only binding to the contract
	MycounterTransactor // Write-only binding to the contract
	MycounterFilterer   // Log filterer for contract events
}

// MycounterCaller is an auto generated read-only Go binding around an Ethereum contract.
type MycounterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MycounterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MycounterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MycounterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MycounterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MycounterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MycounterSession struct {
	Contract     *Mycounter        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MycounterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MycounterCallerSession struct {
	Contract *MycounterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// MycounterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MycounterTransactorSession struct {
	Contract     *MycounterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// MycounterRaw is an auto generated low-level Go binding around an Ethereum contract.
type MycounterRaw struct {
	Contract *Mycounter // Generic contract binding to access the raw methods on
}

// MycounterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MycounterCallerRaw struct {
	Contract *MycounterCaller // Generic read-only contract binding to access the raw methods on
}

// MycounterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MycounterTransactorRaw struct {
	Contract *MycounterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMycounter creates a new instance of Mycounter, bound to a specific deployed contract.
func NewMycounter(address common.Address, backend bind.ContractBackend) (*Mycounter, error) {
	contract, err := bindMycounter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Mycounter{MycounterCaller: MycounterCaller{contract: contract}, MycounterTransactor: MycounterTransactor{contract: contract}, MycounterFilterer: MycounterFilterer{contract: contract}}, nil
}

// NewMycounterCaller creates a new read-only instance of Mycounter, bound to a specific deployed contract.
func NewMycounterCaller(address common.Address, caller bind.ContractCaller) (*MycounterCaller, error) {
	contract, err := bindMycounter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MycounterCaller{contract: contract}, nil
}

// NewMycounterTransactor creates a new write-only instance of Mycounter, bound to a specific deployed contract.
func NewMycounterTransactor(address common.Address, transactor bind.ContractTransactor) (*MycounterTransactor, error) {
	contract, err := bindMycounter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MycounterTransactor{contract: contract}, nil
}

// NewMycounterFilterer creates a new log filterer instance of Mycounter, bound to a specific deployed contract.
func NewMycounterFilterer(address common.Address, filterer bind.ContractFilterer) (*MycounterFilterer, error) {
	contract, err := bindMycounter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MycounterFilterer{contract: contract}, nil
}

// bindMycounter binds a generic wrapper to an already deployed contract.
func bindMycounter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MycounterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Mycounter *MycounterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Mycounter.Contract.MycounterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Mycounter *MycounterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Mycounter.Contract.MycounterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Mycounter *MycounterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Mycounter.Contract.MycounterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Mycounter *MycounterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Mycounter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Mycounter *MycounterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Mycounter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Mycounter *MycounterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Mycounter.Contract.contract.Transact(opts, method, params...)
}

// Count is a free data retrieval call binding the contract method 0x06661abd.
//
// Solidity: function count() view returns(uint256)
func (_Mycounter *MycounterCaller) Count(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Mycounter.contract.Call(opts, &out, "count")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Count is a free data retrieval call binding the contract method 0x06661abd.
//
// Solidity: function count() view returns(uint256)
func (_Mycounter *MycounterSession) Count() (*big.Int, error) {
	return _Mycounter.Contract.Count(&_Mycounter.CallOpts)
}

// Count is a free data retrieval call binding the contract method 0x06661abd.
//
// Solidity: function count() view returns(uint256)
func (_Mycounter *MycounterCallerSession) Count() (*big.Int, error) {
	return _Mycounter.Contract.Count(&_Mycounter.CallOpts)
}

// IncreaseCount is a paid mutator transaction binding the contract method 0xabd1b73d.
//
// Solidity: function increaseCount() returns(uint256)
func (_Mycounter *MycounterTransactor) IncreaseCount(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Mycounter.contract.Transact(opts, "increaseCount")
}

// IncreaseCount is a paid mutator transaction binding the contract method 0xabd1b73d.
//
// Solidity: function increaseCount() returns(uint256)
func (_Mycounter *MycounterSession) IncreaseCount() (*types.Transaction, error) {
	return _Mycounter.Contract.IncreaseCount(&_Mycounter.TransactOpts)
}

// IncreaseCount is a paid mutator transaction binding the contract method 0xabd1b73d.
//
// Solidity: function increaseCount() returns(uint256)
func (_Mycounter *MycounterTransactorSession) IncreaseCount() (*types.Transaction, error) {
	return _Mycounter.Contract.IncreaseCount(&_Mycounter.TransactOpts)
}
