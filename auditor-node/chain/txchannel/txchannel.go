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
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_registry\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_requiredAuditors\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"AlreadyAudited\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRequiredAuditors\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"NotActiveAuditor\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"TxAlreadyExists\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"TxAlreadyFinalized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"TxExpired\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"TxNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"name\":\"AuditRecorded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"}],\"name\":\"TxFinalized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"inputHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"}],\"name\":\"TxOpened\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"WINDOW\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"}],\"name\":\"audit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"getTxAudits\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"auditorsList\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"scoresList\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"getTxSummary\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"inputHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"finalized\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"auditCount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"hasAudited\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nonce\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"inputHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"}],\"name\":\"openTx\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractIAuditorRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"requiredAuditors\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60c060405234801562000010575f80fd5b5060405162001953380380620019538339818101604052810190620000369190620001b7565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff16036200009c576040517fd92e233d00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f8103620000d6576040517f84b7f3c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8173ffffffffffffffffffffffffffffffffffffffff1660808173ffffffffffffffffffffffffffffffffffffffff16815250508060a081815250505050620001fc565b5f80fd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f62000149826200011e565b9050919050565b6200015b816200013d565b811462000166575f80fd5b50565b5f81519050620001798162000150565b92915050565b5f819050919050565b62000193816200017f565b81146200019e575f80fd5b50565b5f81519050620001b18162000188565b92915050565b5f8060408385031215620001d057620001cf6200011a565b5b5f620001df8582860162000169565b9250506020620001f285828601620001a1565b9150509250929050565b60805160a051611720620002335f395f81816105e3015261080f01525f81816101f20152818161062e0152610bb401526117205ff3fe608060405234801561000f575f80fd5b5060043610610091575f3560e01c80637b103999116100645780637b1039991461013057806398f503a01461014e578063a53e54121461017e578063affed0e01461019c578063e6b165fb146101ba57610091565b806330fa62ab146100955780635b5ec14a146100b1578063656aa646146100cf57806367a3e446146100ff575b5f80fd5b6100af60048036038101906100aa9190610d42565b6101f0565b005b6100b961080d565b6040516100c69190610d8f565b60405180910390f35b6100e960048036038101906100e49190610e38565b610831565b6040516100f69190610e97565b60405180910390f35b61011960048036038101906101149190610eb0565b610ab4565b604051610127929190611049565b60405180910390f35b610138610bb2565b60405161014591906110d9565b60405180910390f35b610168600480360381019061016391906110f2565b610bd6565b604051610175919061114a565b60405180910390f35b610186610c00565b6040516101939190610d8f565b60405180910390f35b6101a4610c06565b6040516101b19190610d8f565b60405180910390f35b6101d460048036038101906101cf9190610eb0565b610c0b565b6040516101e797969594939291906111a3565b60405180910390f35b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663b7419ee1336040518263ffffffff1660e01b81526004016102499190611210565b602060405180830381865afa158015610264573d5f803e3d5ffd5b505050506040513d601f19601f820116820180604052508101906102889190611253565b6102c957336040517f2512be4f0000000000000000000000000000000000000000000000000000000081526004016102c09190611210565b60405180910390fd5b5f60015f8481526020019081526020015f2090505f8160030160019054906101000a900467ffffffffffffffff1667ffffffffffffffff160361034357826040517fbce2de4c00000000000000000000000000000000000000000000000000000000815260040161033a9190610e97565b60405180910390fd5b8060030160099054906101000a900460ff161561039757826040517fd268208c00000000000000000000000000000000000000000000000000000000815260040161038e9190610e97565b60405180910390fd5b8060030160019054906101000a900467ffffffffffffffff1667ffffffffffffffff164211156103fe57826040517fdfac8d210000000000000000000000000000000000000000000000000000000081526004016103f59190610e97565b60405180910390fd5b60025f8481526020019081526020015f205f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff161561049b5782336040517f08a12a0800000000000000000000000000000000000000000000000000000000815260040161049292919061127e565b60405180910390fd5b600160025f8581526020019081526020015f205f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055508060040133908060018154018082558091505060019003905f5260205f20015f9091909190916101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508060050182908060018154018082558091505060019003905f5260205f20015f90919091909150553373ffffffffffffffffffffffffffffffffffffffff16837f26929b9ddade03c3e9f8062e45eb3f69449cfc802baba9bd6f73f9d0667397758484600401805490506040516105d99291906112a5565b60405180910390a37f00000000000000000000000000000000000000000000000000000000000000008160040180549050106108085760018160030160096101000a81548160ff0219169083151502179055507f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff16637fc80953848360040184600501856003015f9054906101000a900460ff166040518563ffffffff1660e01b81526004016106a1949392919061146b565b5f604051808303815f87803b1580156106b8575f80fd5b505af11580156106ca573d5f803e3d5ffd5b50505050806001015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16837ff04fd053ad17c2c8560d899cc27366df3063f8a87d57738d5e3457d34f532519836003015f9054906101000a900460ff1660405161074891906114bc565b60405180910390a361080783825f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16836001015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff168460020154856003015f9054906101000a900460ff16866005018054806020026020016040519081016040528092919081815260200182805480156107fd57602002820191905f5260205f20905b8154815260200190600101908083116107e9575b5050505050610cd0565b5b505050565b7f000000000000000000000000000000000000000000000000000000000000000081565b5f8073ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1603610897576040517fd92e233d00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f805f81546108a590611502565b9190508190559050338585854630866040516020016108ca9796959493929190611602565b6040516020818303038152906040528051906020012091505f60015f8481526020019081526020015f2090505f8160030160019054906101000a900467ffffffffffffffff1667ffffffffffffffff161461095c57826040517fb128c51c0000000000000000000000000000000000000000000000000000000081526004016109539190610e97565b60405180910390fd5b5f6102584261096b9190611682565b905033825f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555086826001015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555085826002018190555084826003015f6101000a81548160ff021916908360ff160217905550808260030160016101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055508673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16857f52a54b19347eeee4ebee9de1392962beea24933ef4f2e3f2ee396c837b097b8b898986604051610aa2939291906116b5565b60405180910390a45050509392505050565b6060805f60015f8581526020019081526020015f209050806004018160050181805480602002602001604051908101604052809291908181526020018280548015610b5157602002820191905f5260205f20905b815f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019060010190808311610b08575b5050505050915080805480602002602001604051908101604052809291908181526020018280548015610ba157602002820191905f5260205f20905b815481526020019060010190808311610b8d575b505050505090509250925050915091565b7f000000000000000000000000000000000000000000000000000000000000000081565b6002602052815f5260405f20602052805f5260405f205f915091509054906101000a900460ff1681565b61025881565b5f5481565b5f805f805f805f8060015f8a81526020019081526020015f209050805f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16816001015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff168260020154836003015f9054906101000a900460ff168460030160019054906101000a900467ffffffffffffffff168560030160099054906101000a900460ff168660040180549050975097509750975097509750975050919395979092949650565b505050505050565b5f80fd5b5f819050919050565b610cee81610cdc565b8114610cf8575f80fd5b50565b5f81359050610d0981610ce5565b92915050565b5f819050919050565b610d2181610d0f565b8114610d2b575f80fd5b50565b5f81359050610d3c81610d18565b92915050565b5f8060408385031215610d5857610d57610cd8565b5b5f610d6585828601610cfb565b9250506020610d7685828601610d2e565b9150509250929050565b610d8981610d0f565b82525050565b5f602082019050610da25f830184610d80565b92915050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f610dd182610da8565b9050919050565b610de181610dc7565b8114610deb575f80fd5b50565b5f81359050610dfc81610dd8565b92915050565b5f60ff82169050919050565b610e1781610e02565b8114610e21575f80fd5b50565b5f81359050610e3281610e0e565b92915050565b5f805f60608486031215610e4f57610e4e610cd8565b5b5f610e5c86828701610dee565b9350506020610e6d86828701610cfb565b9250506040610e7e86828701610e24565b9150509250925092565b610e9181610cdc565b82525050565b5f602082019050610eaa5f830184610e88565b92915050565b5f60208284031215610ec557610ec4610cd8565b5b5f610ed284828501610cfb565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b610f0d81610dc7565b82525050565b5f610f1e8383610f04565b60208301905092915050565b5f602082019050919050565b5f610f4082610edb565b610f4a8185610ee5565b9350610f5583610ef5565b805f5b83811015610f85578151610f6c8882610f13565b9750610f7783610f2a565b925050600181019050610f58565b5085935050505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b610fc481610d0f565b82525050565b5f610fd58383610fbb565b60208301905092915050565b5f602082019050919050565b5f610ff782610f92565b6110018185610f9c565b935061100c83610fac565b805f5b8381101561103c5781516110238882610fca565b975061102e83610fe1565b92505060018101905061100f565b5085935050505092915050565b5f6040820190508181035f8301526110618185610f36565b905081810360208301526110758184610fed565b90509392505050565b5f819050919050565b5f6110a161109c61109784610da8565b61107e565b610da8565b9050919050565b5f6110b282611087565b9050919050565b5f6110c3826110a8565b9050919050565b6110d3816110b9565b82525050565b5f6020820190506110ec5f8301846110ca565b92915050565b5f806040838503121561110857611107610cd8565b5b5f61111585828601610cfb565b925050602061112685828601610dee565b9150509250929050565b5f8115159050919050565b61114481611130565b82525050565b5f60208201905061115d5f83018461113b565b92915050565b61116c81610dc7565b82525050565b61117b81610e02565b82525050565b5f67ffffffffffffffff82169050919050565b61119d81611181565b82525050565b5f60e0820190506111b65f83018a611163565b6111c36020830189611163565b6111d06040830188610e88565b6111dd6060830187611172565b6111ea6080830186611194565b6111f760a083018561113b565b61120460c0830184610d80565b98975050505050505050565b5f6020820190506112235f830184611163565b92915050565b61123281611130565b811461123c575f80fd5b50565b5f8151905061124d81611229565b92915050565b5f6020828403121561126857611267610cd8565b5b5f6112758482850161123f565b91505092915050565b5f6040820190506112915f830185610e88565b61129e6020830184611163565b9392505050565b5f6040820190506112b85f830185610d80565b6112c56020830184610d80565b9392505050565b5f81549050919050565b5f819050815f5260205f209050919050565b5f815f1c9050919050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f61132461131f836112e8565b6112f3565b9050919050565b5f6113368254611312565b9050919050565b5f600182019050919050565b5f611353826112cc565b61135d8185610ee5565b9350611368836112d6565b805f5b8381101561139f5761137c8261132b565b6113868882610f13565b97506113918361133d565b92505060018101905061136b565b5085935050505092915050565b5f81549050919050565b5f819050815f5260205f209050919050565b5f819050919050565b5f6113e36113de836112e8565b6113c8565b9050919050565b5f6113f582546113d1565b9050919050565b5f600182019050919050565b5f611412826113ac565b61141c8185610f9c565b9350611427836113b6565b805f5b8381101561145e5761143b826113ea565b6114458882610fca565b9750611450836113fc565b92505060018101905061142a565b5085935050505092915050565b5f60808201905061147e5f830187610e88565b81810360208301526114908186611349565b905081810360408301526114a48185611408565b90506114b36060830184611172565b95945050505050565b5f6020820190506114cf5f830184611172565b92915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f61150c82610d0f565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff820361153e5761153d6114d5565b5b600182019050919050565b5f8160601b9050919050565b5f61155f82611549565b9050919050565b5f61157082611555565b9050919050565b61158861158382610dc7565b611566565b82525050565b5f819050919050565b6115a86115a382610cdc565b61158e565b82525050565b5f8160f81b9050919050565b5f6115c4826115ae565b9050919050565b6115dc6115d782610e02565b6115ba565b82525050565b5f819050919050565b6115fc6115f782610d0f565b6115e2565b82525050565b5f61160d828a611577565b60148201915061161d8289611577565b60148201915061162d8288611597565b60208201915061163d82876115cb565b60018201915061164d82866115eb565b60208201915061165d8285611577565b60148201915061166d82846115eb565b60208201915081905098975050505050505050565b5f61168c82610d0f565b915061169783610d0f565b92508282019050808211156116af576116ae6114d5565b5b92915050565b5f6060820190506116c85f830186610e88565b6116d56020830185611172565b6116e26040830184611194565b94935050505056fea2646970667358221220a27145dc158fc863765a6bcb97645db29452396e2005e3591b9bac3fd550179f64736f6c63430008140033",
}

// TxChannelABI is the input ABI used to generate the binding from.
// Deprecated: Use TxChannelMetaData.ABI instead.
var TxChannelABI = TxChannelMetaData.ABI

// TxChannelBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use TxChannelMetaData.Bin instead.
var TxChannelBin = TxChannelMetaData.Bin

// DeployTxChannel deploys a new Ethereum contract, binding an instance of TxChannel to it.
func DeployTxChannel(auth *bind.TransactOpts, backend bind.ContractBackend, _registry common.Address, _requiredAuditors *big.Int) (common.Address, *types.Transaction, *TxChannel, error) {
	parsed, err := TxChannelMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(TxChannelBin), backend, _registry, _requiredAuditors)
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

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_TxChannel *TxChannelCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TxChannel.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_TxChannel *TxChannelSession) Registry() (common.Address, error) {
	return _TxChannel.Contract.Registry(&_TxChannel.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_TxChannel *TxChannelCallerSession) Registry() (common.Address, error) {
	return _TxChannel.Contract.Registry(&_TxChannel.CallOpts)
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
