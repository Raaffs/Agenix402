// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package txchannel

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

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
	_ = time.Tick
	_ = context.Background
)

// IAgentRegistryMetaData contains all meta data concerning the IAgentRegistry contract.
var IAgentRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agentAddr\",\"type\":\"address\"}],\"name\":\"slashtrustscore\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IAgentRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use IAgentRegistryMetaData.ABI instead.
var IAgentRegistryABI = IAgentRegistryMetaData.ABI

// IAgentRegistry is an auto generated Go binding around an Ethereum contract.
type IAgentRegistry struct {
	IAgentRegistryCaller     // Read-only binding to the contract
	IAgentRegistryTransactor // Write-only binding to the contract
	IAgentRegistryFilterer   // Log filterer for contract events
}

// IAgentRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type IAgentRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAgentRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IAgentRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAgentRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IAgentRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAgentRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IAgentRegistrySession struct {
	Contract     *IAgentRegistry   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IAgentRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IAgentRegistryCallerSession struct {
	Contract *IAgentRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// IAgentRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IAgentRegistryTransactorSession struct {
	Contract     *IAgentRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// IAgentRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type IAgentRegistryRaw struct {
	Contract *IAgentRegistry // Generic contract binding to access the raw methods on
}

// IAgentRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IAgentRegistryCallerRaw struct {
	Contract *IAgentRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// IAgentRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IAgentRegistryTransactorRaw struct {
	Contract *IAgentRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIAgentRegistry creates a new instance of IAgentRegistry, bound to a specific deployed contract.
func NewIAgentRegistry(address common.Address, backend bind.ContractBackend) (*IAgentRegistry, error) {
	contract, err := bindIAgentRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IAgentRegistry{IAgentRegistryCaller: IAgentRegistryCaller{contract: contract}, IAgentRegistryTransactor: IAgentRegistryTransactor{contract: contract}, IAgentRegistryFilterer: IAgentRegistryFilterer{contract: contract}}, nil
}

// NewIAgentRegistryCaller creates a new read-only instance of IAgentRegistry, bound to a specific deployed contract.
func NewIAgentRegistryCaller(address common.Address, caller bind.ContractCaller) (*IAgentRegistryCaller, error) {
	contract, err := bindIAgentRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IAgentRegistryCaller{contract: contract}, nil
}

// NewIAgentRegistryTransactor creates a new write-only instance of IAgentRegistry, bound to a specific deployed contract.
func NewIAgentRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*IAgentRegistryTransactor, error) {
	contract, err := bindIAgentRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IAgentRegistryTransactor{contract: contract}, nil
}

// NewIAgentRegistryFilterer creates a new log filterer instance of IAgentRegistry, bound to a specific deployed contract.
func NewIAgentRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*IAgentRegistryFilterer, error) {
	contract, err := bindIAgentRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IAgentRegistryFilterer{contract: contract}, nil
}

// bindIAgentRegistry binds a generic wrapper to an already deployed contract.
func bindIAgentRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IAgentRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAgentRegistry *IAgentRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAgentRegistry.Contract.IAgentRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAgentRegistry *IAgentRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAgentRegistry.Contract.IAgentRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAgentRegistry *IAgentRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAgentRegistry.Contract.IAgentRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAgentRegistry *IAgentRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAgentRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAgentRegistry *IAgentRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAgentRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAgentRegistry *IAgentRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAgentRegistry.Contract.contract.Transact(opts, method, params...)
}

// Slashtrustscore is a paid mutator transaction binding the contract method 0xe34c9d9a.
//
// Solidity: function slashtrustscore(address agentAddr) returns()
func (_IAgentRegistry *IAgentRegistryTransactor) Slashtrustscore(opts *bind.TransactOpts, agentAddr common.Address) (*types.Transaction, error) {
	return _IAgentRegistry.contract.Transact(opts, "slashtrustscore", agentAddr)
}

// Slashtrustscore is a paid mutator transaction binding the contract method 0xe34c9d9a.
//
// Solidity: function slashtrustscore(address agentAddr) returns()
func (_IAgentRegistry *IAgentRegistrySession) Slashtrustscore(agentAddr common.Address) (*types.Transaction, error) {
	return _IAgentRegistry.Contract.Slashtrustscore(&_IAgentRegistry.TransactOpts, agentAddr)
}

// Slashtrustscore is a paid mutator transaction binding the contract method 0xe34c9d9a.
//
// Solidity: function slashtrustscore(address agentAddr) returns()
func (_IAgentRegistry *IAgentRegistryTransactorSession) Slashtrustscore(agentAddr common.Address) (*types.Transaction, error) {
	return _IAgentRegistry.Contract.Slashtrustscore(&_IAgentRegistry.TransactOpts, agentAddr)
}

// IAuditorRegistryMetaData contains all meta data concerning the IAuditorRegistry contract.
var IAuditorRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"isActiveAuditor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"auditorList\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"scores\",\"type\":\"uint256[]\"},{\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"}],\"name\":\"slashscore\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IAuditorRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use IAuditorRegistryMetaData.ABI instead.
var IAuditorRegistryABI = IAuditorRegistryMetaData.ABI

// IAuditorRegistry is an auto generated Go binding around an Ethereum contract.
type IAuditorRegistry struct {
	IAuditorRegistryCaller     // Read-only binding to the contract
	IAuditorRegistryTransactor // Write-only binding to the contract
	IAuditorRegistryFilterer   // Log filterer for contract events
}

// IAuditorRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type IAuditorRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAuditorRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IAuditorRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAuditorRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IAuditorRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAuditorRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IAuditorRegistrySession struct {
	Contract     *IAuditorRegistry // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IAuditorRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IAuditorRegistryCallerSession struct {
	Contract *IAuditorRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// IAuditorRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IAuditorRegistryTransactorSession struct {
	Contract     *IAuditorRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// IAuditorRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type IAuditorRegistryRaw struct {
	Contract *IAuditorRegistry // Generic contract binding to access the raw methods on
}

// IAuditorRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IAuditorRegistryCallerRaw struct {
	Contract *IAuditorRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// IAuditorRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IAuditorRegistryTransactorRaw struct {
	Contract *IAuditorRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIAuditorRegistry creates a new instance of IAuditorRegistry, bound to a specific deployed contract.
func NewIAuditorRegistry(address common.Address, backend bind.ContractBackend) (*IAuditorRegistry, error) {
	contract, err := bindIAuditorRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IAuditorRegistry{IAuditorRegistryCaller: IAuditorRegistryCaller{contract: contract}, IAuditorRegistryTransactor: IAuditorRegistryTransactor{contract: contract}, IAuditorRegistryFilterer: IAuditorRegistryFilterer{contract: contract}}, nil
}

// NewIAuditorRegistryCaller creates a new read-only instance of IAuditorRegistry, bound to a specific deployed contract.
func NewIAuditorRegistryCaller(address common.Address, caller bind.ContractCaller) (*IAuditorRegistryCaller, error) {
	contract, err := bindIAuditorRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IAuditorRegistryCaller{contract: contract}, nil
}

// NewIAuditorRegistryTransactor creates a new write-only instance of IAuditorRegistry, bound to a specific deployed contract.
func NewIAuditorRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*IAuditorRegistryTransactor, error) {
	contract, err := bindIAuditorRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IAuditorRegistryTransactor{contract: contract}, nil
}

// NewIAuditorRegistryFilterer creates a new log filterer instance of IAuditorRegistry, bound to a specific deployed contract.
func NewIAuditorRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*IAuditorRegistryFilterer, error) {
	contract, err := bindIAuditorRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IAuditorRegistryFilterer{contract: contract}, nil
}

// bindIAuditorRegistry binds a generic wrapper to an already deployed contract.
func bindIAuditorRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IAuditorRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAuditorRegistry *IAuditorRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAuditorRegistry.Contract.IAuditorRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAuditorRegistry *IAuditorRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAuditorRegistry.Contract.IAuditorRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAuditorRegistry *IAuditorRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAuditorRegistry.Contract.IAuditorRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAuditorRegistry *IAuditorRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAuditorRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAuditorRegistry *IAuditorRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAuditorRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAuditorRegistry *IAuditorRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAuditorRegistry.Contract.contract.Transact(opts, method, params...)
}

// IsActiveAuditor is a free data retrieval call binding the contract method 0xb7419ee1.
//
// Solidity: function isActiveAuditor(address auditor) view returns(bool)
func (_IAuditorRegistry *IAuditorRegistryCaller) IsActiveAuditor(opts *bind.CallOpts, auditor common.Address) (bool, error) {
	var out []interface{}
	err := _IAuditorRegistry.contract.Call(opts, &out, "isActiveAuditor", auditor)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsActiveAuditor is a free data retrieval call binding the contract method 0xb7419ee1.
//
// Solidity: function isActiveAuditor(address auditor) view returns(bool)
func (_IAuditorRegistry *IAuditorRegistrySession) IsActiveAuditor(auditor common.Address) (bool, error) {
	return _IAuditorRegistry.Contract.IsActiveAuditor(&_IAuditorRegistry.CallOpts, auditor)
}

// IsActiveAuditor is a free data retrieval call binding the contract method 0xb7419ee1.
//
// Solidity: function isActiveAuditor(address auditor) view returns(bool)
func (_IAuditorRegistry *IAuditorRegistryCallerSession) IsActiveAuditor(auditor common.Address) (bool, error) {
	return _IAuditorRegistry.Contract.IsActiveAuditor(&_IAuditorRegistry.CallOpts, auditor)
}

// Slashscore is a paid mutator transaction binding the contract method 0x7fc80953.
//
// Solidity: function slashscore(bytes32 txId, address[] auditorList, uint256[] scores, uint8 mode) returns()
func (_IAuditorRegistry *IAuditorRegistryTransactor) Slashscore(opts *bind.TransactOpts, txId [32]byte, auditorList []common.Address, scores []*big.Int, mode uint8) (*types.Transaction, error) {
	return _IAuditorRegistry.contract.Transact(opts, "slashscore", txId, auditorList, scores, mode)
}

// Slashscore is a paid mutator transaction binding the contract method 0x7fc80953.
//
// Solidity: function slashscore(bytes32 txId, address[] auditorList, uint256[] scores, uint8 mode) returns()
func (_IAuditorRegistry *IAuditorRegistrySession) Slashscore(txId [32]byte, auditorList []common.Address, scores []*big.Int, mode uint8) (*types.Transaction, error) {
	return _IAuditorRegistry.Contract.Slashscore(&_IAuditorRegistry.TransactOpts, txId, auditorList, scores, mode)
}

// Slashscore is a paid mutator transaction binding the contract method 0x7fc80953.
//
// Solidity: function slashscore(bytes32 txId, address[] auditorList, uint256[] scores, uint8 mode) returns()
func (_IAuditorRegistry *IAuditorRegistryTransactorSession) Slashscore(txId [32]byte, auditorList []common.Address, scores []*big.Int, mode uint8) (*types.Transaction, error) {
	return _IAuditorRegistry.Contract.Slashscore(&_IAuditorRegistry.TransactOpts, txId, auditorList, scores, mode)
}

// TxChannelMetaData contains all meta data concerning the TxChannel contract.
var TxChannelMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_auditorRegistry\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_agentRegistry\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_requiredAuditors\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"AlreadyAudited\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRequiredAuditors\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"NotActiveAuditor\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"TxAlreadyExists\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"TxAlreadyFinalized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"TxExpired\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"TxNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"name\":\"AuditRecorded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"}],\"name\":\"TxFinalized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"inputHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"}],\"name\":\"TxOpened\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"WINDOW\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"agentSlash\",\"outputs\":[{\"internalType\":\"contractIAgentRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"}],\"name\":\"audit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"auditorSlash\",\"outputs\":[{\"internalType\":\"contractIAuditorRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"getTxAudits\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"auditorsList\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"scoresList\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"getTxSummary\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"inputHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"finalized\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"auditCount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"hasAudited\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nonce\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"inputHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"}],\"name\":\"openTx\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"requiredAuditors\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60e060405234801562000010575f80fd5b5060405162001b2338038062001b23833981810160405281019062000036919062000224565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1614806200009c57505f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff16145b15620000d4576040517fd92e233d00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f81036200010e576040517f84b7f3c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8273ffffffffffffffffffffffffffffffffffffffff1660808173ffffffffffffffffffffffffffffffffffffffff16815250508173ffffffffffffffffffffffffffffffffffffffff1660a08173ffffffffffffffffffffffffffffffffffffffff16815250508060c081815250505050506200027d565b5f80fd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f620001b6826200018b565b9050919050565b620001c881620001aa565b8114620001d3575f80fd5b50565b5f81519050620001e681620001bd565b92915050565b5f819050919050565b6200020081620001ec565b81146200020b575f80fd5b50565b5f815190506200021e81620001f5565b92915050565b5f805f606084860312156200023e576200023d62000187565b5b5f6200024d86828701620001d6565b93505060206200026086828701620001d6565b925050604062000273868287016200020e565b9150509250925092565b60805160a05160c05161185f620002c45f395f818161060c01526108f101525f81816106570152610cba01525f818161021b015281816107100152610c96015261185f5ff3fe608060405234801561000f575f80fd5b506004361061009c575f3560e01c8063944173ca11610064578063944173ca1461015957806398f503a014610177578063a53e5412146101a7578063affed0e0146101c5578063e6b165fb146101e35761009c565b806330fa62ab146100a05780635b5ec14a146100bc578063656aa646146100da57806367a3e4461461010a578063776f12921461013b575b5f80fd5b6100ba60048036038101906100b59190610e48565b610219565b005b6100c46108ef565b6040516100d19190610e95565b60405180910390f35b6100f460048036038101906100ef9190610f3e565b610913565b6040516101019190610f9d565b60405180910390f35b610124600480360381019061011f9190610fb6565b610b96565b60405161013292919061114f565b60405180910390f35b610143610c94565b60405161015091906111df565b60405180910390f35b610161610cb8565b60405161016e9190611218565b60405180910390f35b610191600480360381019061018c9190611231565b610cdc565b60405161019e9190611289565b60405180910390f35b6101af610d06565b6040516101bc9190610e95565b60405180910390f35b6101cd610d0c565b6040516101da9190610e95565b60405180910390f35b6101fd60048036038101906101f89190610fb6565b610d11565b60405161021097969594939291906112e2565b60405180910390f35b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663b7419ee1336040518263ffffffff1660e01b8152600401610272919061134f565b602060405180830381865afa15801561028d573d5f803e3d5ffd5b505050506040513d601f19601f820116820180604052508101906102b19190611392565b6102f257336040517f2512be4f0000000000000000000000000000000000000000000000000000000081526004016102e9919061134f565b60405180910390fd5b5f60015f8481526020019081526020015f2090505f8160030160019054906101000a900467ffffffffffffffff1667ffffffffffffffff160361036c57826040517fbce2de4c0000000000000000000000000000000000000000000000000000000081526004016103639190610f9d565b60405180910390fd5b8060030160099054906101000a900460ff16156103c057826040517fd268208c0000000000000000000000000000000000000000000000000000000081526004016103b79190610f9d565b60405180910390fd5b8060030160019054906101000a900467ffffffffffffffff1667ffffffffffffffff1642111561042757826040517fdfac8d2100000000000000000000000000000000000000000000000000000000815260040161041e9190610f9d565b60405180910390fd5b60025f8481526020019081526020015f205f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16156104c45782336040517f08a12a080000000000000000000000000000000000000000000000000000000081526004016104bb9291906113bd565b60405180910390fd5b600160025f8581526020019081526020015f205f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055508060040133908060018154018082558091505060019003905f5260205f20015f9091909190916101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508060050182908060018154018082558091505060019003905f5260205f20015f90919091909150553373ffffffffffffffffffffffffffffffffffffffff16837f26929b9ddade03c3e9f8062e45eb3f69449cfc802baba9bd6f73f9d0667397758484600401805490506040516106029291906113e4565b60405180910390a37f00000000000000000000000000000000000000000000000000000000000000008160040180549050106108ea5760018160030160096101000a81548160ff0219169083151502179055507f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663e34c9d9a60015f8681526020019081526020015f206001015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff166040518263ffffffff1660e01b81526004016106e1919061134f565b5f604051808303815f87803b1580156106f8575f80fd5b505af115801561070a573d5f803e3d5ffd5b505050507f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff16637fc80953848360040184600501856003015f9054906101000a900460ff166040518563ffffffff1660e01b815260040161078394939291906115aa565b5f604051808303815f87803b15801561079a575f80fd5b505af11580156107ac573d5f803e3d5ffd5b50505050806001015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16837ff04fd053ad17c2c8560d899cc27366df3063f8a87d57738d5e3457d34f532519836003015f9054906101000a900460ff1660405161082a91906115fb565b60405180910390a36108e983825f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16836001015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff168460020154856003015f9054906101000a900460ff16866005018054806020026020016040519081016040528092919081815260200182805480156108df57602002820191905f5260205f20905b8154815260200190600101908083116108cb575b5050505050610dd6565b5b505050565b7f000000000000000000000000000000000000000000000000000000000000000081565b5f8073ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1603610979576040517fd92e233d00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f805f815461098790611641565b9190508190559050338585854630866040516020016109ac9796959493929190611741565b6040516020818303038152906040528051906020012091505f60015f8481526020019081526020015f2090505f8160030160019054906101000a900467ffffffffffffffff1667ffffffffffffffff1614610a3e57826040517fb128c51c000000000000000000000000000000000000000000000000000000008152600401610a359190610f9d565b60405180910390fd5b5f61025842610a4d91906117c1565b905033825f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555086826001015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555085826002018190555084826003015f6101000a81548160ff021916908360ff160217905550808260030160016101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055508673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16857f52a54b19347eeee4ebee9de1392962beea24933ef4f2e3f2ee396c837b097b8b898986604051610b84939291906117f4565b60405180910390a45050509392505050565b6060805f60015f8581526020019081526020015f209050806004018160050181805480602002602001604051908101604052809291908181526020018280548015610c3357602002820191905f5260205f20905b815f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019060010190808311610bea575b5050505050915080805480602002602001604051908101604052809291908181526020018280548015610c8357602002820191905f5260205f20905b815481526020019060010190808311610c6f575b505050505090509250925050915091565b7f000000000000000000000000000000000000000000000000000000000000000081565b7f000000000000000000000000000000000000000000000000000000000000000081565b6002602052815f5260405f20602052805f5260405f205f915091509054906101000a900460ff1681565b61025881565b5f5481565b5f805f805f805f8060015f8a81526020019081526020015f209050805f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16816001015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff168260020154836003015f9054906101000a900460ff168460030160019054906101000a900467ffffffffffffffff168560030160099054906101000a900460ff168660040180549050975097509750975097509750975050919395979092949650565b505050505050565b5f80fd5b5f819050919050565b610df481610de2565b8114610dfe575f80fd5b50565b5f81359050610e0f81610deb565b92915050565b5f819050919050565b610e2781610e15565b8114610e31575f80fd5b50565b5f81359050610e4281610e1e565b92915050565b5f8060408385031215610e5e57610e5d610dde565b5b5f610e6b85828601610e01565b9250506020610e7c85828601610e34565b9150509250929050565b610e8f81610e15565b82525050565b5f602082019050610ea85f830184610e86565b92915050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f610ed782610eae565b9050919050565b610ee781610ecd565b8114610ef1575f80fd5b50565b5f81359050610f0281610ede565b92915050565b5f60ff82169050919050565b610f1d81610f08565b8114610f27575f80fd5b50565b5f81359050610f3881610f14565b92915050565b5f805f60608486031215610f5557610f54610dde565b5b5f610f6286828701610ef4565b9350506020610f7386828701610e01565b9250506040610f8486828701610f2a565b9150509250925092565b610f9781610de2565b82525050565b5f602082019050610fb05f830184610f8e565b92915050565b5f60208284031215610fcb57610fca610dde565b5b5f610fd884828501610e01565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b61101381610ecd565b82525050565b5f611024838361100a565b60208301905092915050565b5f602082019050919050565b5f61104682610fe1565b6110508185610feb565b935061105b83610ffb565b805f5b8381101561108b5781516110728882611019565b975061107d83611030565b92505060018101905061105e565b5085935050505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b6110ca81610e15565b82525050565b5f6110db83836110c1565b60208301905092915050565b5f602082019050919050565b5f6110fd82611098565b61110781856110a2565b9350611112836110b2565b805f5b8381101561114257815161112988826110d0565b9750611134836110e7565b925050600181019050611115565b5085935050505092915050565b5f6040820190508181035f830152611167818561103c565b9050818103602083015261117b81846110f3565b90509392505050565b5f819050919050565b5f6111a76111a261119d84610eae565b611184565b610eae565b9050919050565b5f6111b88261118d565b9050919050565b5f6111c9826111ae565b9050919050565b6111d9816111bf565b82525050565b5f6020820190506111f25f8301846111d0565b92915050565b5f611202826111ae565b9050919050565b611212816111f8565b82525050565b5f60208201905061122b5f830184611209565b92915050565b5f806040838503121561124757611246610dde565b5b5f61125485828601610e01565b925050602061126585828601610ef4565b9150509250929050565b5f8115159050919050565b6112838161126f565b82525050565b5f60208201905061129c5f83018461127a565b92915050565b6112ab81610ecd565b82525050565b6112ba81610f08565b82525050565b5f67ffffffffffffffff82169050919050565b6112dc816112c0565b82525050565b5f60e0820190506112f55f83018a6112a2565b61130260208301896112a2565b61130f6040830188610f8e565b61131c60608301876112b1565b61132960808301866112d3565b61133660a083018561127a565b61134360c0830184610e86565b98975050505050505050565b5f6020820190506113625f8301846112a2565b92915050565b6113718161126f565b811461137b575f80fd5b50565b5f8151905061138c81611368565b92915050565b5f602082840312156113a7576113a6610dde565b5b5f6113b48482850161137e565b91505092915050565b5f6040820190506113d05f830185610f8e565b6113dd60208301846112a2565b9392505050565b5f6040820190506113f75f830185610e86565b6114046020830184610e86565b9392505050565b5f81549050919050565b5f819050815f5260205f209050919050565b5f815f1c9050919050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f61146361145e83611427565b611432565b9050919050565b5f6114758254611451565b9050919050565b5f600182019050919050565b5f6114928261140b565b61149c8185610feb565b93506114a783611415565b805f5b838110156114de576114bb8261146a565b6114c58882611019565b97506114d08361147c565b9250506001810190506114aa565b5085935050505092915050565b5f81549050919050565b5f819050815f5260205f209050919050565b5f819050919050565b5f61152261151d83611427565b611507565b9050919050565b5f6115348254611510565b9050919050565b5f600182019050919050565b5f611551826114eb565b61155b81856110a2565b9350611566836114f5565b805f5b8381101561159d5761157a82611529565b61158488826110d0565b975061158f8361153b565b925050600181019050611569565b5085935050505092915050565b5f6080820190506115bd5f830187610f8e565b81810360208301526115cf8186611488565b905081810360408301526115e38185611547565b90506115f260608301846112b1565b95945050505050565b5f60208201905061160e5f8301846112b1565b92915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f61164b82610e15565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff820361167d5761167c611614565b5b600182019050919050565b5f8160601b9050919050565b5f61169e82611688565b9050919050565b5f6116af82611694565b9050919050565b6116c76116c282610ecd565b6116a5565b82525050565b5f819050919050565b6116e76116e282610de2565b6116cd565b82525050565b5f8160f81b9050919050565b5f611703826116ed565b9050919050565b61171b61171682610f08565b6116f9565b82525050565b5f819050919050565b61173b61173682610e15565b611721565b82525050565b5f61174c828a6116b6565b60148201915061175c82896116b6565b60148201915061176c82886116d6565b60208201915061177c828761170a565b60018201915061178c828661172a565b60208201915061179c82856116b6565b6014820191506117ac828461172a565b60208201915081905098975050505050505050565b5f6117cb82610e15565b91506117d683610e15565b92508282019050808211156117ee576117ed611614565b5b92915050565b5f6060820190506118075f830186610f8e565b61181460208301856112b1565b61182160408301846112d3565b94935050505056fea2646970667358221220913794d3775233c9574420777850a8265a8c8fb910760aac2fc731667da0237664736f6c63430008140033",
}

// TxChannelABI is the input ABI used to generate the binding from.
// Deprecated: Use TxChannelMetaData.ABI instead.
var TxChannelABI = TxChannelMetaData.ABI

// TxChannelBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use TxChannelMetaData.Bin instead.
var TxChannelBin = TxChannelMetaData.Bin

// DeployTxChannel deploys a new Ethereum contract, binding an instance of TxChannel to it.
func DeployTxChannel(auth *bind.TransactOpts, backend bind.ContractBackend, _auditorRegistry common.Address, _agentRegistry common.Address, _requiredAuditors *big.Int) (common.Address, *types.Transaction, *TxChannel, error) {
	parsed, err := TxChannelMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(TxChannelBin), backend, _auditorRegistry, _agentRegistry, _requiredAuditors)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &TxChannel{TxChannelCaller: TxChannelCaller{contract: contract}, TxChannelTransactor: TxChannelTransactor{contract: contract}, TxChannelFilterer: TxChannelFilterer{contract: contract}}, nil
}

// TxChannel is an auto generated Go binding around an Ethereum contract.
type TxChannel struct {
	TxChannelCaller     // Read-only binding to the contract
	TxChannelTransactor // Write-only binding to the contract
	TxChannelFilterer   // Log filterer for contract events
}

// TxChannelCaller is an auto generated read-only Go binding around an Ethereum contract.
type TxChannelCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TxChannelTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TxChannelTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TxChannelFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TxChannelFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TxChannelSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TxChannelSession struct {
	Contract     *TxChannel        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TxChannelCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TxChannelCallerSession struct {
	Contract *TxChannelCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// TxChannelTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TxChannelTransactorSession struct {
	Contract     *TxChannelTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// TxChannelRaw is an auto generated low-level Go binding around an Ethereum contract.
type TxChannelRaw struct {
	Contract *TxChannel // Generic contract binding to access the raw methods on
}

// TxChannelCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TxChannelCallerRaw struct {
	Contract *TxChannelCaller // Generic read-only contract binding to access the raw methods on
}

// TxChannelTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TxChannelTransactorRaw struct {
	Contract *TxChannelTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTxChannel creates a new instance of TxChannel, bound to a specific deployed contract.
func NewTxChannel(address common.Address, backend bind.ContractBackend) (*TxChannel, error) {
	contract, err := bindTxChannel(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TxChannel{TxChannelCaller: TxChannelCaller{contract: contract}, TxChannelTransactor: TxChannelTransactor{contract: contract}, TxChannelFilterer: TxChannelFilterer{contract: contract}}, nil
}

// NewTxChannelCaller creates a new read-only instance of TxChannel, bound to a specific deployed contract.
func NewTxChannelCaller(address common.Address, caller bind.ContractCaller) (*TxChannelCaller, error) {
	contract, err := bindTxChannel(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TxChannelCaller{contract: contract}, nil
}

// NewTxChannelTransactor creates a new write-only instance of TxChannel, bound to a specific deployed contract.
func NewTxChannelTransactor(address common.Address, transactor bind.ContractTransactor) (*TxChannelTransactor, error) {
	contract, err := bindTxChannel(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TxChannelTransactor{contract: contract}, nil
}

// NewTxChannelFilterer creates a new log filterer instance of TxChannel, bound to a specific deployed contract.
func NewTxChannelFilterer(address common.Address, filterer bind.ContractFilterer) (*TxChannelFilterer, error) {
	contract, err := bindTxChannel(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TxChannelFilterer{contract: contract}, nil
}

// bindTxChannel binds a generic wrapper to an already deployed contract.
func bindTxChannel(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TxChannelMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TxChannel *TxChannelRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TxChannel.Contract.TxChannelCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TxChannel *TxChannelRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TxChannel.Contract.TxChannelTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TxChannel *TxChannelRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TxChannel.Contract.TxChannelTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TxChannel *TxChannelCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TxChannel.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TxChannel *TxChannelTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TxChannel.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TxChannel *TxChannelTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TxChannel.Contract.contract.Transact(opts, method, params...)
}

// WINDOW is a free data retrieval call binding the contract method 0xa53e5412.
//
// Solidity: function WINDOW() view returns(uint256)
func (_TxChannel *TxChannelCaller) WINDOW(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TxChannel.contract.Call(opts, &out, "WINDOW")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// WINDOW is a free data retrieval call binding the contract method 0xa53e5412.
//
// Solidity: function WINDOW() view returns(uint256)
func (_TxChannel *TxChannelSession) WINDOW() (*big.Int, error) {
	return _TxChannel.Contract.WINDOW(&_TxChannel.CallOpts)
}

// WINDOW is a free data retrieval call binding the contract method 0xa53e5412.
//
// Solidity: function WINDOW() view returns(uint256)
func (_TxChannel *TxChannelCallerSession) WINDOW() (*big.Int, error) {
	return _TxChannel.Contract.WINDOW(&_TxChannel.CallOpts)
}

// AgentSlash is a free data retrieval call binding the contract method 0x944173ca.
//
// Solidity: function agentSlash() view returns(address)
func (_TxChannel *TxChannelCaller) AgentSlash(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TxChannel.contract.Call(opts, &out, "agentSlash")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AgentSlash is a free data retrieval call binding the contract method 0x944173ca.
//
// Solidity: function agentSlash() view returns(address)
func (_TxChannel *TxChannelSession) AgentSlash() (common.Address, error) {
	return _TxChannel.Contract.AgentSlash(&_TxChannel.CallOpts)
}

// AgentSlash is a free data retrieval call binding the contract method 0x944173ca.
//
// Solidity: function agentSlash() view returns(address)
func (_TxChannel *TxChannelCallerSession) AgentSlash() (common.Address, error) {
	return _TxChannel.Contract.AgentSlash(&_TxChannel.CallOpts)
}

// AuditorSlash is a free data retrieval call binding the contract method 0x776f1292.
//
// Solidity: function auditorSlash() view returns(address)
func (_TxChannel *TxChannelCaller) AuditorSlash(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TxChannel.contract.Call(opts, &out, "auditorSlash")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AuditorSlash is a free data retrieval call binding the contract method 0x776f1292.
//
// Solidity: function auditorSlash() view returns(address)
func (_TxChannel *TxChannelSession) AuditorSlash() (common.Address, error) {
	return _TxChannel.Contract.AuditorSlash(&_TxChannel.CallOpts)
}

// AuditorSlash is a free data retrieval call binding the contract method 0x776f1292.
//
// Solidity: function auditorSlash() view returns(address)
func (_TxChannel *TxChannelCallerSession) AuditorSlash() (common.Address, error) {
	return _TxChannel.Contract.AuditorSlash(&_TxChannel.CallOpts)
}

// GetTxAudits is a free data retrieval call binding the contract method 0x67a3e446.
//
// Solidity: function getTxAudits(bytes32 txId) view returns(address[] auditorsList, uint256[] scoresList)
func (_TxChannel *TxChannelCaller) GetTxAudits(opts *bind.CallOpts, txId [32]byte) (struct {
	AuditorsList []common.Address
	ScoresList   []*big.Int
}, error) {
	var out []interface{}
	err := _TxChannel.contract.Call(opts, &out, "getTxAudits", txId)

	outstruct := new(struct {
		AuditorsList []common.Address
		ScoresList   []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AuditorsList = *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	outstruct.ScoresList = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetTxAudits is a free data retrieval call binding the contract method 0x67a3e446.
//
// Solidity: function getTxAudits(bytes32 txId) view returns(address[] auditorsList, uint256[] scoresList)
func (_TxChannel *TxChannelSession) GetTxAudits(txId [32]byte) (struct {
	AuditorsList []common.Address
	ScoresList   []*big.Int
}, error) {
	return _TxChannel.Contract.GetTxAudits(&_TxChannel.CallOpts, txId)
}

// GetTxAudits is a free data retrieval call binding the contract method 0x67a3e446.
//
// Solidity: function getTxAudits(bytes32 txId) view returns(address[] auditorsList, uint256[] scoresList)
func (_TxChannel *TxChannelCallerSession) GetTxAudits(txId [32]byte) (struct {
	AuditorsList []common.Address
	ScoresList   []*big.Int
}, error) {
	return _TxChannel.Contract.GetTxAudits(&_TxChannel.CallOpts, txId)
}

// GetTxSummary is a free data retrieval call binding the contract method 0xe6b165fb.
//
// Solidity: function getTxSummary(bytes32 txId) view returns(address from, address agent, bytes32 inputHash, uint8 mode, uint64 expiresAt, bool finalized, uint256 auditCount)
func (_TxChannel *TxChannelCaller) GetTxSummary(opts *bind.CallOpts, txId [32]byte) (struct {
	From       common.Address
	Agent      common.Address
	InputHash  [32]byte
	Mode       uint8
	ExpiresAt  uint64
	Finalized  bool
	AuditCount *big.Int
}, error) {
	var out []interface{}
	err := _TxChannel.contract.Call(opts, &out, "getTxSummary", txId)

	outstruct := new(struct {
		From       common.Address
		Agent      common.Address
		InputHash  [32]byte
		Mode       uint8
		ExpiresAt  uint64
		Finalized  bool
		AuditCount *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.From = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Agent = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.InputHash = *abi.ConvertType(out[2], new([32]byte)).(*[32]byte)
	outstruct.Mode = *abi.ConvertType(out[3], new(uint8)).(*uint8)
	outstruct.ExpiresAt = *abi.ConvertType(out[4], new(uint64)).(*uint64)
	outstruct.Finalized = *abi.ConvertType(out[5], new(bool)).(*bool)
	outstruct.AuditCount = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTxSummary is a free data retrieval call binding the contract method 0xe6b165fb.
//
// Solidity: function getTxSummary(bytes32 txId) view returns(address from, address agent, bytes32 inputHash, uint8 mode, uint64 expiresAt, bool finalized, uint256 auditCount)
func (_TxChannel *TxChannelSession) GetTxSummary(txId [32]byte) (struct {
	From       common.Address
	Agent      common.Address
	InputHash  [32]byte
	Mode       uint8
	ExpiresAt  uint64
	Finalized  bool
	AuditCount *big.Int
}, error) {
	return _TxChannel.Contract.GetTxSummary(&_TxChannel.CallOpts, txId)
}

// GetTxSummary is a free data retrieval call binding the contract method 0xe6b165fb.
//
// Solidity: function getTxSummary(bytes32 txId) view returns(address from, address agent, bytes32 inputHash, uint8 mode, uint64 expiresAt, bool finalized, uint256 auditCount)
func (_TxChannel *TxChannelCallerSession) GetTxSummary(txId [32]byte) (struct {
	From       common.Address
	Agent      common.Address
	InputHash  [32]byte
	Mode       uint8
	ExpiresAt  uint64
	Finalized  bool
	AuditCount *big.Int
}, error) {
	return _TxChannel.Contract.GetTxSummary(&_TxChannel.CallOpts, txId)
}

// HasAudited is a free data retrieval call binding the contract method 0x98f503a0.
//
// Solidity: function hasAudited(bytes32 , address ) view returns(bool)
func (_TxChannel *TxChannelCaller) HasAudited(opts *bind.CallOpts, arg0 [32]byte, arg1 common.Address) (bool, error) {
	var out []interface{}
	err := _TxChannel.contract.Call(opts, &out, "hasAudited", arg0, arg1)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasAudited is a free data retrieval call binding the contract method 0x98f503a0.
//
// Solidity: function hasAudited(bytes32 , address ) view returns(bool)
func (_TxChannel *TxChannelSession) HasAudited(arg0 [32]byte, arg1 common.Address) (bool, error) {
	return _TxChannel.Contract.HasAudited(&_TxChannel.CallOpts, arg0, arg1)
}

// HasAudited is a free data retrieval call binding the contract method 0x98f503a0.
//
// Solidity: function hasAudited(bytes32 , address ) view returns(bool)
func (_TxChannel *TxChannelCallerSession) HasAudited(arg0 [32]byte, arg1 common.Address) (bool, error) {
	return _TxChannel.Contract.HasAudited(&_TxChannel.CallOpts, arg0, arg1)
}

// Nonce is a free data retrieval call binding the contract method 0xaffed0e0.
//
// Solidity: function nonce() view returns(uint256)
func (_TxChannel *TxChannelCaller) Nonce(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TxChannel.contract.Call(opts, &out, "nonce")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonce is a free data retrieval call binding the contract method 0xaffed0e0.
//
// Solidity: function nonce() view returns(uint256)
func (_TxChannel *TxChannelSession) Nonce() (*big.Int, error) {
	return _TxChannel.Contract.Nonce(&_TxChannel.CallOpts)
}

// Nonce is a free data retrieval call binding the contract method 0xaffed0e0.
//
// Solidity: function nonce() view returns(uint256)
func (_TxChannel *TxChannelCallerSession) Nonce() (*big.Int, error) {
	return _TxChannel.Contract.Nonce(&_TxChannel.CallOpts)
}

// RequiredAuditors is a free data retrieval call binding the contract method 0x5b5ec14a.
//
// Solidity: function requiredAuditors() view returns(uint256)
func (_TxChannel *TxChannelCaller) RequiredAuditors(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TxChannel.contract.Call(opts, &out, "requiredAuditors")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RequiredAuditors is a free data retrieval call binding the contract method 0x5b5ec14a.
//
// Solidity: function requiredAuditors() view returns(uint256)
func (_TxChannel *TxChannelSession) RequiredAuditors() (*big.Int, error) {
	return _TxChannel.Contract.RequiredAuditors(&_TxChannel.CallOpts)
}

// RequiredAuditors is a free data retrieval call binding the contract method 0x5b5ec14a.
//
// Solidity: function requiredAuditors() view returns(uint256)
func (_TxChannel *TxChannelCallerSession) RequiredAuditors() (*big.Int, error) {
	return _TxChannel.Contract.RequiredAuditors(&_TxChannel.CallOpts)
}

// Audit is a paid mutator transaction binding the contract method 0x30fa62ab.
//
// Solidity: function audit(bytes32 txId, uint256 score) returns()
func (_TxChannel *TxChannelTransactor) Audit(opts *bind.TransactOpts, txId [32]byte, score *big.Int) (*types.Transaction, error) {
	return _TxChannel.contract.Transact(opts, "audit", txId, score)
}

// Audit is a paid mutator transaction binding the contract method 0x30fa62ab.
//
// Solidity: function audit(bytes32 txId, uint256 score) returns()
func (_TxChannel *TxChannelSession) Audit(txId [32]byte, score *big.Int) (*types.Transaction, error) {
	return _TxChannel.Contract.Audit(&_TxChannel.TransactOpts, txId, score)
}

// Audit is a paid mutator transaction binding the contract method 0x30fa62ab.
//
// Solidity: function audit(bytes32 txId, uint256 score) returns()
func (_TxChannel *TxChannelTransactorSession) Audit(txId [32]byte, score *big.Int) (*types.Transaction, error) {
	return _TxChannel.Contract.Audit(&_TxChannel.TransactOpts, txId, score)
}

// OpenTx is a paid mutator transaction binding the contract method 0x656aa646.
//
// Solidity: function openTx(address agent, bytes32 inputHash, uint8 mode) returns(bytes32 txId)
func (_TxChannel *TxChannelTransactor) OpenTx(opts *bind.TransactOpts, agent common.Address, inputHash [32]byte, mode uint8) (*types.Transaction, error) {
	return _TxChannel.contract.Transact(opts, "openTx", agent, inputHash, mode)
}

// OpenTx is a paid mutator transaction binding the contract method 0x656aa646.
//
// Solidity: function openTx(address agent, bytes32 inputHash, uint8 mode) returns(bytes32 txId)
func (_TxChannel *TxChannelSession) OpenTx(agent common.Address, inputHash [32]byte, mode uint8) (*types.Transaction, error) {
	return _TxChannel.Contract.OpenTx(&_TxChannel.TransactOpts, agent, inputHash, mode)
}

// OpenTx is a paid mutator transaction binding the contract method 0x656aa646.
//
// Solidity: function openTx(address agent, bytes32 inputHash, uint8 mode) returns(bytes32 txId)
func (_TxChannel *TxChannelTransactorSession) OpenTx(agent common.Address, inputHash [32]byte, mode uint8) (*types.Transaction, error) {
	return _TxChannel.Contract.OpenTx(&_TxChannel.TransactOpts, agent, inputHash, mode)
}

// TxChannelAuditRecordedIterator is returned from FilterAuditRecorded and is used to iterate over the raw logs and unpacked data for AuditRecorded events raised by the TxChannel contract.
type TxChannelAuditRecordedIterator struct {
	Event *TxChannelAuditRecorded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TxChannelAuditRecordedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TxChannelAuditRecorded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TxChannelAuditRecorded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TxChannelAuditRecordedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TxChannelAuditRecordedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TxChannelAuditRecorded represents a AuditRecorded event raised by the TxChannel contract.
type TxChannelAuditRecorded struct {
	TxId    [32]byte
	Auditor common.Address
	Score   *big.Int
	Count   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterAuditRecorded is a free log retrieval operation binding the contract event 0x26929b9ddade03c3e9f8062e45eb3f69449cfc802baba9bd6f73f9d066739775.
//
// Solidity: event AuditRecorded(bytes32 indexed txId, address indexed auditor, uint256 score, uint256 count)
func (_TxChannel *TxChannelFilterer) FilterAuditRecorded(opts *bind.FilterOpts, txId [][32]byte, auditor []common.Address) (*TxChannelAuditRecordedIterator, error) {

	var txIdRule []interface{}
	for _, txIdItem := range txId {
		txIdRule = append(txIdRule, txIdItem)
	}
	var auditorRule []interface{}
	for _, auditorItem := range auditor {
		auditorRule = append(auditorRule, auditorItem)
	}

	logs, sub, err := _TxChannel.contract.FilterLogs(opts, "AuditRecorded", txIdRule, auditorRule)
	if err != nil {
		return nil, err
	}
	return &TxChannelAuditRecordedIterator{contract: _TxChannel.contract, event: "AuditRecorded", logs: logs, sub: sub}, nil
}

// WatchAuditRecorded is a free log subscription operation binding the contract event 0x26929b9ddade03c3e9f8062e45eb3f69449cfc802baba9bd6f73f9d066739775.
//
// Solidity: event AuditRecorded(bytes32 indexed txId, address indexed auditor, uint256 score, uint256 count)
func (_TxChannel *TxChannelFilterer) WatchAuditRecorded(opts *bind.WatchOpts, sink chan<- *TxChannelAuditRecorded, txId [][32]byte, auditor []common.Address) (event.Subscription, error) {

	var txIdRule []interface{}
	for _, txIdItem := range txId {
		txIdRule = append(txIdRule, txIdItem)
	}
	var auditorRule []interface{}
	for _, auditorItem := range auditor {
		auditorRule = append(auditorRule, auditorItem)
	}

	logs, sub, err := _TxChannel.contract.WatchLogs(opts, "AuditRecorded", txIdRule, auditorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TxChannelAuditRecorded)
				if err := _TxChannel.contract.UnpackLog(event, "AuditRecorded", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAuditRecorded is a log parse operation binding the contract event 0x26929b9ddade03c3e9f8062e45eb3f69449cfc802baba9bd6f73f9d066739775.
//
// Solidity: event AuditRecorded(bytes32 indexed txId, address indexed auditor, uint256 score, uint256 count)
func (_TxChannel *TxChannelFilterer) ParseAuditRecorded(log types.Log) (*TxChannelAuditRecorded, error) {
	event := new(TxChannelAuditRecorded)
	if err := _TxChannel.contract.UnpackLog(event, "AuditRecorded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TxChannelTxFinalizedIterator is returned from FilterTxFinalized and is used to iterate over the raw logs and unpacked data for TxFinalized events raised by the TxChannel contract.
type TxChannelTxFinalizedIterator struct {
	Event *TxChannelTxFinalized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TxChannelTxFinalizedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TxChannelTxFinalized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TxChannelTxFinalized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TxChannelTxFinalizedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TxChannelTxFinalizedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TxChannelTxFinalized represents a TxFinalized event raised by the TxChannel contract.
type TxChannelTxFinalized struct {
	TxId  [32]byte
	Agent common.Address
	Mode  uint8
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTxFinalized is a free log retrieval operation binding the contract event 0xf04fd053ad17c2c8560d899cc27366df3063f8a87d57738d5e3457d34f532519.
//
// Solidity: event TxFinalized(bytes32 indexed txId, address indexed agent, uint8 mode)
func (_TxChannel *TxChannelFilterer) FilterTxFinalized(opts *bind.FilterOpts, txId [][32]byte, agent []common.Address) (*TxChannelTxFinalizedIterator, error) {

	var txIdRule []interface{}
	for _, txIdItem := range txId {
		txIdRule = append(txIdRule, txIdItem)
	}
	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	logs, sub, err := _TxChannel.contract.FilterLogs(opts, "TxFinalized", txIdRule, agentRule)
	if err != nil {
		return nil, err
	}
	return &TxChannelTxFinalizedIterator{contract: _TxChannel.contract, event: "TxFinalized", logs: logs, sub: sub}, nil
}

// WatchTxFinalized is a free log subscription operation binding the contract event 0xf04fd053ad17c2c8560d899cc27366df3063f8a87d57738d5e3457d34f532519.
//
// Solidity: event TxFinalized(bytes32 indexed txId, address indexed agent, uint8 mode)
func (_TxChannel *TxChannelFilterer) WatchTxFinalized(opts *bind.WatchOpts, sink chan<- *TxChannelTxFinalized, txId [][32]byte, agent []common.Address) (event.Subscription, error) {

	var txIdRule []interface{}
	for _, txIdItem := range txId {
		txIdRule = append(txIdRule, txIdItem)
	}
	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	logs, sub, err := _TxChannel.contract.WatchLogs(opts, "TxFinalized", txIdRule, agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TxChannelTxFinalized)
				if err := _TxChannel.contract.UnpackLog(event, "TxFinalized", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTxFinalized is a log parse operation binding the contract event 0xf04fd053ad17c2c8560d899cc27366df3063f8a87d57738d5e3457d34f532519.
//
// Solidity: event TxFinalized(bytes32 indexed txId, address indexed agent, uint8 mode)
func (_TxChannel *TxChannelFilterer) ParseTxFinalized(log types.Log) (*TxChannelTxFinalized, error) {
	event := new(TxChannelTxFinalized)
	if err := _TxChannel.contract.UnpackLog(event, "TxFinalized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TxChannelTxOpenedIterator is returned from FilterTxOpened and is used to iterate over the raw logs and unpacked data for TxOpened events raised by the TxChannel contract.
type TxChannelTxOpenedIterator struct {
	Event *TxChannelTxOpened // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TxChannelTxOpenedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TxChannelTxOpened)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TxChannelTxOpened)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TxChannelTxOpenedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TxChannelTxOpenedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TxChannelTxOpened represents a TxOpened event raised by the TxChannel contract.
type TxChannelTxOpened struct {
	TxId      [32]byte
	From      common.Address
	Agent     common.Address
	InputHash [32]byte
	Mode      uint8
	ExpiresAt uint64
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterTxOpened is a free log retrieval operation binding the contract event 0x52a54b19347eeee4ebee9de1392962beea24933ef4f2e3f2ee396c837b097b8b.
//
// Solidity: event TxOpened(bytes32 indexed txId, address indexed from, address indexed agent, bytes32 inputHash, uint8 mode, uint64 expiresAt)
func (_TxChannel *TxChannelFilterer) FilterTxOpened(opts *bind.FilterOpts, txId [][32]byte, from []common.Address, agent []common.Address) (*TxChannelTxOpenedIterator, error) {

	var txIdRule []interface{}
	for _, txIdItem := range txId {
		txIdRule = append(txIdRule, txIdItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	logs, sub, err := _TxChannel.contract.FilterLogs(opts, "TxOpened", txIdRule, fromRule, agentRule)
	if err != nil {
		return nil, err
	}
	return &TxChannelTxOpenedIterator{contract: _TxChannel.contract, event: "TxOpened", logs: logs, sub: sub}, nil
}

// WatchTxOpened is a free log subscription operation binding the contract event 0x52a54b19347eeee4ebee9de1392962beea24933ef4f2e3f2ee396c837b097b8b.
//
// Solidity: event TxOpened(bytes32 indexed txId, address indexed from, address indexed agent, bytes32 inputHash, uint8 mode, uint64 expiresAt)
func (_TxChannel *TxChannelFilterer) WatchTxOpened(opts *bind.WatchOpts, sink chan<- *TxChannelTxOpened, txId [][32]byte, from []common.Address, agent []common.Address) (event.Subscription, error) {

	var txIdRule []interface{}
	for _, txIdItem := range txId {
		txIdRule = append(txIdRule, txIdItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	logs, sub, err := _TxChannel.contract.WatchLogs(opts, "TxOpened", txIdRule, fromRule, agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TxChannelTxOpened)
				if err := _TxChannel.contract.UnpackLog(event, "TxOpened", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTxOpened is a log parse operation binding the contract event 0x52a54b19347eeee4ebee9de1392962beea24933ef4f2e3f2ee396c837b097b8b.
//
// Solidity: event TxOpened(bytes32 indexed txId, address indexed from, address indexed agent, bytes32 inputHash, uint8 mode, uint64 expiresAt)
func (_TxChannel *TxChannelFilterer) ParseTxOpened(log types.Log) (*TxChannelTxOpened, error) {
	event := new(TxChannelTxOpened)
	if err := _TxChannel.contract.UnpackLog(event, "TxOpened", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
