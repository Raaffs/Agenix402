// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package agentregistry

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

// AgentRegistryAgent is an auto generated low-level Go binding around an user-defined struct.
type AgentRegistryAgent struct {
	Agent      common.Address
	RiskScore  *big.Int
	TrustScore *big.Int
}

// AgentRegistryMetaData contains all meta data concerning the AgentRegistry contract.
var AgentRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_maxRiskLevel\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxAnomalyScore\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"AlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidWeights\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"precompile\",\"type\":\"address\"}],\"name\":\"PrecompileFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"agentCardURI\",\"type\":\"string\"}],\"name\":\"AgentRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"riskScore\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"reason\",\"type\":\"string\"}],\"name\":\"AgentReject\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"AI_ANOMALY_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"AI_RISK_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"INITIAL_TRUST_SCORE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"riskScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"}],\"internalType\":\"structAgentRegistry.Agent\",\"name\":\"agent\",\"type\":\"tuple\"},{\"internalType\":\"string\",\"name\":\"agentCardURI\",\"type\":\"string\"}],\"name\":\"Register\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"agents\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"riskScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"anomalyWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"fetchPrecompileSignals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"level\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"anomalyScore\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"flagged\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"getLatestAgentTrustScore\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"riskWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_riskWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_anomalyWeight\",\"type\":\"uint256\"}],\"name\":\"setWeights\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x6080604052603c60055560286006553480156200001a575f80fd5b506040516200144b3803806200144b8339818101604052810190620000409190620000d1565b335f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508160018190555080600281905550505062000116565b5f80fd5b5f819050919050565b620000ad8162000099565b8114620000b8575f80fd5b50565b5f81519050620000cb81620000a2565b92915050565b5f8060408385031215620000ea57620000e962000095565b5b5f620000f985828601620000bb565b92505060206200010c85828601620000bb565b9150509250929050565b61132780620001245f395ff3fe608060405234801561000f575f80fd5b506004361061009c575f3560e01c8063632b6b1111610064578063632b6b1114610149578063a39ec2a414610167578063a91a36e914610197578063ef6ffef2146101b5578063fd66091e146101d15761009c565b806323cd6cb5146100a057806333ef346e146100d35780633d95872c146100f15780634d5f1cab1461010f57806362ba6f131461012b575b5f80fd5b6100ba60048036038101906100b59190610aa6565b610203565b6040516100ca9493929190610b03565b60405180910390f35b6100db6104d0565b6040516100e89190610b55565b60405180910390f35b6100f96104d6565b6040516101069190610b6e565b60405180910390f35b61012960048036038101906101249190610cff565b6104dc565b005b6101336108c1565b6040516101409190610b55565b60405180910390f35b6101516108c7565b60405161015e9190610b6e565b60405180910390f35b610181600480360381019061017c9190610aa6565b6108cd565b60405161018e9190610b6e565b60405180910390f35b61019f610916565b6040516101ac9190610b6e565b60405180910390f35b6101cf60048036038101906101ca9190610d5c565b61091b565b005b6101eb60048036038101906101e69190610aa6565b6109f6565b6040516101fa93929190610d9a565b60405180910390f35b5f805f805f80610b0173ffffffffffffffffffffffffffffffffffffffff166368e2a75b60e01b8860405160200161023b9190610e14565b60405160208183030381529060405260405160240161025a9190610ea8565b604051602081830303815290604052907bffffffffffffffffffffffffffffffffffffffffffffffffffffffff19166020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff83818316178352505050506040516102c49190610f02565b5f60405180830381855afa9150503d805f81146102fc576040519150601f19603f3d011682016040523d82523d5f602084013e610301565b606091505b5091509150811580610314575060408151105b1561035857610b016040517feb8d043a00000000000000000000000000000000000000000000000000000000815260040161034f9190610b55565b60405180910390fd5b8080602001905181019061036c9190610f2c565b80965081975050505f80610b0273ffffffffffffffffffffffffffffffffffffffff16635331383560e01b8a60326040516024016103ab929190610f6a565b604051602081830303815290604052907bffffffffffffffffffffffffffffffffffffffffffffffffffffffff19166020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff83818316178352505050506040516104159190610f02565b5f60405180830381855afa9150503d805f811461044d576040519150601f19603f3d011682016040523d82523d5f602084013e610452565b606091505b5091509150811580610465575060408151105b156104a957610b026040517feb8d043a0000000000000000000000000000000000000000000000000000000081526004016104a09190610b55565b60405180910390fd5b808060200190518101906104bd9190610fbb565b8096508197505050505050509193509193565b610b0281565b60065481565b5f73ffffffffffffffffffffffffffffffffffffffff16835f015173ffffffffffffffffffffffffffffffffffffffff1603610544576040517fd92e233d00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff1660045f855f015173ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff161461061857825f01516040517f45ed80e900000000000000000000000000000000000000000000000000000000815260040161060f9190610b55565b60405180910390fd5b5f805f80610628875f0151610203565b93509350935093505f6064600654846106419190611026565b6005548761064f9190611026565b6106599190611067565b61066391906110c7565b90505f63ffffffff80168211610679578161067f565b63ffffffff5b905082156106e357885f015173ffffffffffffffffffffffffffffffffffffffff167f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d4552826040516106d0919061116f565b60405180910390a25050505050506108bc565b60015485111561074957885f015173ffffffffffffffffffffffffffffffffffffffff167f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d45528260405161073691906111e5565b60405180910390a25050505050506108bc565b6003548211156107af57885f015173ffffffffffffffffffffffffffffffffffffffff167f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d45528260405161079c919061125b565b60405180910390a25050505050506108bc565b8189602001818152505060328960400181815250508860045f8b5f015173ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f820151815f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506020820151816001015560408201518160020155905050885f015173ffffffffffffffffffffffffffffffffffffffff167f77284e1a75d149ef26161b755b08a0af1ea0723010e19e79bce5626d693581f8838a8a6040516108ad939291906112c1565b60405180910390a25050505050505b505050565b610b0181565b60055481565b5f60045f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20600201549050919050565b603281565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461099f576040517f30cd747100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b606481836109ad9190611067565b146109e4576040517f84677ce800000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b81600581905550806006819055505050565b6004602052805f5260405f205f91509050805f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16908060010154908060020154905083565b5f604051905090565b5f80fd5b5f80fd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f610a7582610a4c565b9050919050565b610a8581610a6b565b8114610a8f575f80fd5b50565b5f81359050610aa081610a7c565b92915050565b5f60208284031215610abb57610aba610a44565b5b5f610ac884828501610a92565b91505092915050565b5f819050919050565b610ae381610ad1565b82525050565b5f8115159050919050565b610afd81610ae9565b82525050565b5f608082019050610b165f830187610ada565b610b236020830186610ada565b610b306040830185610ada565b610b3d6060830184610af4565b95945050505050565b610b4f81610a6b565b82525050565b5f602082019050610b685f830184610b46565b92915050565b5f602082019050610b815f830184610ada565b92915050565b5f80fd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b610bd182610b8b565b810181811067ffffffffffffffff82111715610bf057610bef610b9b565b5b80604052505050565b5f610c02610a3b565b9050610c0e8282610bc8565b919050565b610c1c81610ad1565b8114610c26575f80fd5b50565b5f81359050610c3781610c13565b92915050565b5f60608284031215610c5257610c51610b87565b5b610c5c6060610bf9565b90505f610c6b84828501610a92565b5f830152506020610c7e84828501610c29565b6020830152506040610c9284828501610c29565b60408301525092915050565b5f80fd5b5f80fd5b5f80fd5b5f8083601f840112610cbf57610cbe610c9e565b5b8235905067ffffffffffffffff811115610cdc57610cdb610ca2565b5b602083019150836001820283011115610cf857610cf7610ca6565b5b9250929050565b5f805f60808486031215610d1657610d15610a44565b5b5f610d2386828701610c3d565b935050606084013567ffffffffffffffff811115610d4457610d43610a48565b5b610d5086828701610caa565b92509250509250925092565b5f8060408385031215610d7257610d71610a44565b5b5f610d7f85828601610c29565b9250506020610d9085828601610c29565b9150509250929050565b5f606082019050610dad5f830186610b46565b610dba6020830185610ada565b610dc76040830184610ada565b949350505050565b5f8160601b9050919050565b5f610de582610dcf565b9050919050565b5f610df682610ddb565b9050919050565b610e0e610e0982610a6b565b610dec565b82525050565b5f610e1f8284610dfd565b60148201915081905092915050565b5f81519050919050565b5f82825260208201905092915050565b5f5b83811015610e65578082015181840152602081019050610e4a565b5f8484015250505050565b5f610e7a82610e2e565b610e848185610e38565b9350610e94818560208601610e48565b610e9d81610b8b565b840191505092915050565b5f6020820190508181035f830152610ec08184610e70565b905092915050565b5f81905092915050565b5f610edc82610e2e565b610ee68185610ec8565b9350610ef6818560208601610e48565b80840191505092915050565b5f610f0d8284610ed2565b915081905092915050565b5f81519050610f2681610c13565b92915050565b5f8060408385031215610f4257610f41610a44565b5b5f610f4f85828601610f18565b9250506020610f6085828601610f18565b9150509250929050565b5f604082019050610f7d5f830185610b46565b610f8a6020830184610ada565b9392505050565b610f9a81610ae9565b8114610fa4575f80fd5b50565b5f81519050610fb581610f91565b92915050565b5f8060408385031215610fd157610fd0610a44565b5b5f610fde85828601610f18565b9250506020610fef85828601610fa7565b9150509250929050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f61103082610ad1565b915061103b83610ad1565b925082820261104981610ad1565b915082820484148315176110605761105f610ff9565b5b5092915050565b5f61107182610ad1565b915061107c83610ad1565b925082820190508082111561109457611093610ff9565b5b92915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601260045260245ffd5b5f6110d182610ad1565b91506110dc83610ad1565b9250826110ec576110eb61109a565b5b828204905092915050565b5f63ffffffff82169050919050565b61110f816110f7565b82525050565b5f82825260208201905092915050565b7f616920616e6f6d616c7920666c616767656400000000000000000000000000005f82015250565b5f611159601283611115565b915061116482611125565b602082019050919050565b5f6040820190506111825f830184611106565b81810360208301526111938161114d565b905092915050565b7f7269736b206c6576656c206578636565646564000000000000000000000000005f82015250565b5f6111cf601383611115565b91506111da8261119b565b602082019050919050565b5f6040820190506111f85f830184611106565b8181036020830152611209816111c3565b905092915050565b7f636f6d706f73697465207269736b2073636f72652065786365656465640000005f82015250565b5f611245601d83611115565b915061125082611211565b602082019050919050565b5f60408201905061126e5f830184611106565b818103602083015261127f81611239565b905092915050565b828183375f83830152505050565b5f6112a08385611115565b93506112ad838584611287565b6112b683610b8b565b840190509392505050565b5f6040820190506112d45f830186610ada565b81810360208301526112e7818486611295565b905094935050505056fea2646970667358221220182c789e1ee71637d199ae0ac9e1f1829dce8a23cf6dd9e648f7bb0420182b5c64736f6c63430008180033",
}

// AgentRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use AgentRegistryMetaData.ABI instead.
var AgentRegistryABI = AgentRegistryMetaData.ABI

// AgentRegistryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use AgentRegistryMetaData.Bin instead.
var AgentRegistryBin = AgentRegistryMetaData.Bin

// DeployAgentRegistry deploys a new Ethereum contract, binding an instance of AgentRegistry to it.
func DeployAgentRegistry(auth *bind.TransactOpts, backend bind.ContractBackend, _maxRiskLevel *big.Int, _maxAnomalyScore *big.Int) (common.Address, *types.Transaction, *AgentRegistry, error) {
	parsed, err := AgentRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(AgentRegistryBin), backend, _maxRiskLevel, _maxAnomalyScore)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &AgentRegistry{AgentRegistryCaller: AgentRegistryCaller{contract: contract}, AgentRegistryTransactor: AgentRegistryTransactor{contract: contract}, AgentRegistryFilterer: AgentRegistryFilterer{contract: contract}}, nil
}

// AgentRegistry is an auto generated Go binding around an Ethereum contract.
type AgentRegistry struct {
	AgentRegistryCaller     // Read-only binding to the contract
	AgentRegistryTransactor // Write-only binding to the contract
	AgentRegistryFilterer   // Log filterer for contract events
}

// AgentRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type AgentRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AgentRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AgentRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AgentRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AgentRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AgentRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AgentRegistrySession struct {
	Contract     *AgentRegistry    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AgentRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AgentRegistryCallerSession struct {
	Contract *AgentRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// AgentRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AgentRegistryTransactorSession struct {
	Contract     *AgentRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// AgentRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type AgentRegistryRaw struct {
	Contract *AgentRegistry // Generic contract binding to access the raw methods on
}

// AgentRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AgentRegistryCallerRaw struct {
	Contract *AgentRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// AgentRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AgentRegistryTransactorRaw struct {
	Contract *AgentRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAgentRegistry creates a new instance of AgentRegistry, bound to a specific deployed contract.
func NewAgentRegistry(address common.Address, backend bind.ContractBackend) (*AgentRegistry, error) {
	contract, err := bindAgentRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AgentRegistry{AgentRegistryCaller: AgentRegistryCaller{contract: contract}, AgentRegistryTransactor: AgentRegistryTransactor{contract: contract}, AgentRegistryFilterer: AgentRegistryFilterer{contract: contract}}, nil
}

// NewAgentRegistryCaller creates a new read-only instance of AgentRegistry, bound to a specific deployed contract.
func NewAgentRegistryCaller(address common.Address, caller bind.ContractCaller) (*AgentRegistryCaller, error) {
	contract, err := bindAgentRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AgentRegistryCaller{contract: contract}, nil
}

// NewAgentRegistryTransactor creates a new write-only instance of AgentRegistry, bound to a specific deployed contract.
func NewAgentRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*AgentRegistryTransactor, error) {
	contract, err := bindAgentRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AgentRegistryTransactor{contract: contract}, nil
}

// NewAgentRegistryFilterer creates a new log filterer instance of AgentRegistry, bound to a specific deployed contract.
func NewAgentRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*AgentRegistryFilterer, error) {
	contract, err := bindAgentRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AgentRegistryFilterer{contract: contract}, nil
}

// bindAgentRegistry binds a generic wrapper to an already deployed contract.
func bindAgentRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AgentRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AgentRegistry *AgentRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AgentRegistry.Contract.AgentRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AgentRegistry *AgentRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AgentRegistry.Contract.AgentRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AgentRegistry *AgentRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AgentRegistry.Contract.AgentRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AgentRegistry *AgentRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AgentRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AgentRegistry *AgentRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AgentRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AgentRegistry *AgentRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AgentRegistry.Contract.contract.Transact(opts, method, params...)
}

// AIANOMALYPRECOMPILE is a free data retrieval call binding the contract method 0x33ef346e.
//
// Solidity: function AI_ANOMALY_PRECOMPILE() view returns(address)
func (_AgentRegistry *AgentRegistryCaller) AIANOMALYPRECOMPILE(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "AI_ANOMALY_PRECOMPILE")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AIANOMALYPRECOMPILE is a free data retrieval call binding the contract method 0x33ef346e.
//
// Solidity: function AI_ANOMALY_PRECOMPILE() view returns(address)
func (_AgentRegistry *AgentRegistrySession) AIANOMALYPRECOMPILE() (common.Address, error) {
	return _AgentRegistry.Contract.AIANOMALYPRECOMPILE(&_AgentRegistry.CallOpts)
}

// AIANOMALYPRECOMPILE is a free data retrieval call binding the contract method 0x33ef346e.
//
// Solidity: function AI_ANOMALY_PRECOMPILE() view returns(address)
func (_AgentRegistry *AgentRegistryCallerSession) AIANOMALYPRECOMPILE() (common.Address, error) {
	return _AgentRegistry.Contract.AIANOMALYPRECOMPILE(&_AgentRegistry.CallOpts)
}

// AIRISKPRECOMPILE is a free data retrieval call binding the contract method 0x62ba6f13.
//
// Solidity: function AI_RISK_PRECOMPILE() view returns(address)
func (_AgentRegistry *AgentRegistryCaller) AIRISKPRECOMPILE(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "AI_RISK_PRECOMPILE")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AIRISKPRECOMPILE is a free data retrieval call binding the contract method 0x62ba6f13.
//
// Solidity: function AI_RISK_PRECOMPILE() view returns(address)
func (_AgentRegistry *AgentRegistrySession) AIRISKPRECOMPILE() (common.Address, error) {
	return _AgentRegistry.Contract.AIRISKPRECOMPILE(&_AgentRegistry.CallOpts)
}

// AIRISKPRECOMPILE is a free data retrieval call binding the contract method 0x62ba6f13.
//
// Solidity: function AI_RISK_PRECOMPILE() view returns(address)
func (_AgentRegistry *AgentRegistryCallerSession) AIRISKPRECOMPILE() (common.Address, error) {
	return _AgentRegistry.Contract.AIRISKPRECOMPILE(&_AgentRegistry.CallOpts)
}

// INITIALTRUSTSCORE is a free data retrieval call binding the contract method 0xa91a36e9.
//
// Solidity: function INITIAL_TRUST_SCORE() view returns(uint256)
func (_AgentRegistry *AgentRegistryCaller) INITIALTRUSTSCORE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "INITIAL_TRUST_SCORE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// INITIALTRUSTSCORE is a free data retrieval call binding the contract method 0xa91a36e9.
//
// Solidity: function INITIAL_TRUST_SCORE() view returns(uint256)
func (_AgentRegistry *AgentRegistrySession) INITIALTRUSTSCORE() (*big.Int, error) {
	return _AgentRegistry.Contract.INITIALTRUSTSCORE(&_AgentRegistry.CallOpts)
}

// INITIALTRUSTSCORE is a free data retrieval call binding the contract method 0xa91a36e9.
//
// Solidity: function INITIAL_TRUST_SCORE() view returns(uint256)
func (_AgentRegistry *AgentRegistryCallerSession) INITIALTRUSTSCORE() (*big.Int, error) {
	return _AgentRegistry.Contract.INITIALTRUSTSCORE(&_AgentRegistry.CallOpts)
}

// Agents is a free data retrieval call binding the contract method 0xfd66091e.
//
// Solidity: function agents(address ) view returns(address agent, uint256 riskScore, uint256 trustScore)
func (_AgentRegistry *AgentRegistryCaller) Agents(opts *bind.CallOpts, arg0 common.Address) (struct {
	Agent      common.Address
	RiskScore  *big.Int
	TrustScore *big.Int
}, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "agents", arg0)

	outstruct := new(struct {
		Agent      common.Address
		RiskScore  *big.Int
		TrustScore *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Agent = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.RiskScore = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TrustScore = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Agents is a free data retrieval call binding the contract method 0xfd66091e.
//
// Solidity: function agents(address ) view returns(address agent, uint256 riskScore, uint256 trustScore)
func (_AgentRegistry *AgentRegistrySession) Agents(arg0 common.Address) (struct {
	Agent      common.Address
	RiskScore  *big.Int
	TrustScore *big.Int
}, error) {
	return _AgentRegistry.Contract.Agents(&_AgentRegistry.CallOpts, arg0)
}

// Agents is a free data retrieval call binding the contract method 0xfd66091e.
//
// Solidity: function agents(address ) view returns(address agent, uint256 riskScore, uint256 trustScore)
func (_AgentRegistry *AgentRegistryCallerSession) Agents(arg0 common.Address) (struct {
	Agent      common.Address
	RiskScore  *big.Int
	TrustScore *big.Int
}, error) {
	return _AgentRegistry.Contract.Agents(&_AgentRegistry.CallOpts, arg0)
}

// AnomalyWeight is a free data retrieval call binding the contract method 0x3d95872c.
//
// Solidity: function anomalyWeight() view returns(uint256)
func (_AgentRegistry *AgentRegistryCaller) AnomalyWeight(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "anomalyWeight")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AnomalyWeight is a free data retrieval call binding the contract method 0x3d95872c.
//
// Solidity: function anomalyWeight() view returns(uint256)
func (_AgentRegistry *AgentRegistrySession) AnomalyWeight() (*big.Int, error) {
	return _AgentRegistry.Contract.AnomalyWeight(&_AgentRegistry.CallOpts)
}

// AnomalyWeight is a free data retrieval call binding the contract method 0x3d95872c.
//
// Solidity: function anomalyWeight() view returns(uint256)
func (_AgentRegistry *AgentRegistryCallerSession) AnomalyWeight() (*big.Int, error) {
	return _AgentRegistry.Contract.AnomalyWeight(&_AgentRegistry.CallOpts)
}

// FetchPrecompileSignals is a free data retrieval call binding the contract method 0x23cd6cb5.
//
// Solidity: function fetchPrecompileSignals(address account) view returns(uint256 score, uint256 level, uint256 anomalyScore, bool flagged)
func (_AgentRegistry *AgentRegistryCaller) FetchPrecompileSignals(opts *bind.CallOpts, account common.Address) (struct {
	Score        *big.Int
	Level        *big.Int
	AnomalyScore *big.Int
	Flagged      bool
}, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "fetchPrecompileSignals", account)

	outstruct := new(struct {
		Score        *big.Int
		Level        *big.Int
		AnomalyScore *big.Int
		Flagged      bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Score = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Level = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.AnomalyScore = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Flagged = *abi.ConvertType(out[3], new(bool)).(*bool)

	return *outstruct, err

}

// FetchPrecompileSignals is a free data retrieval call binding the contract method 0x23cd6cb5.
//
// Solidity: function fetchPrecompileSignals(address account) view returns(uint256 score, uint256 level, uint256 anomalyScore, bool flagged)
func (_AgentRegistry *AgentRegistrySession) FetchPrecompileSignals(account common.Address) (struct {
	Score        *big.Int
	Level        *big.Int
	AnomalyScore *big.Int
	Flagged      bool
}, error) {
	return _AgentRegistry.Contract.FetchPrecompileSignals(&_AgentRegistry.CallOpts, account)
}

// FetchPrecompileSignals is a free data retrieval call binding the contract method 0x23cd6cb5.
//
// Solidity: function fetchPrecompileSignals(address account) view returns(uint256 score, uint256 level, uint256 anomalyScore, bool flagged)
func (_AgentRegistry *AgentRegistryCallerSession) FetchPrecompileSignals(account common.Address) (struct {
	Score        *big.Int
	Level        *big.Int
	AnomalyScore *big.Int
	Flagged      bool
}, error) {
	return _AgentRegistry.Contract.FetchPrecompileSignals(&_AgentRegistry.CallOpts, account)
}

// GetLatestAgentTrustScore is a free data retrieval call binding the contract method 0xa39ec2a4.
//
// Solidity: function getLatestAgentTrustScore(address agent) view returns(uint256)
func (_AgentRegistry *AgentRegistryCaller) GetLatestAgentTrustScore(opts *bind.CallOpts, agent common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "getLatestAgentTrustScore", agent)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLatestAgentTrustScore is a free data retrieval call binding the contract method 0xa39ec2a4.
//
// Solidity: function getLatestAgentTrustScore(address agent) view returns(uint256)
func (_AgentRegistry *AgentRegistrySession) GetLatestAgentTrustScore(agent common.Address) (*big.Int, error) {
	return _AgentRegistry.Contract.GetLatestAgentTrustScore(&_AgentRegistry.CallOpts, agent)
}

// GetLatestAgentTrustScore is a free data retrieval call binding the contract method 0xa39ec2a4.
//
// Solidity: function getLatestAgentTrustScore(address agent) view returns(uint256)
func (_AgentRegistry *AgentRegistryCallerSession) GetLatestAgentTrustScore(agent common.Address) (*big.Int, error) {
	return _AgentRegistry.Contract.GetLatestAgentTrustScore(&_AgentRegistry.CallOpts, agent)
}

// RiskWeight is a free data retrieval call binding the contract method 0x632b6b11.
//
// Solidity: function riskWeight() view returns(uint256)
func (_AgentRegistry *AgentRegistryCaller) RiskWeight(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "riskWeight")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RiskWeight is a free data retrieval call binding the contract method 0x632b6b11.
//
// Solidity: function riskWeight() view returns(uint256)
func (_AgentRegistry *AgentRegistrySession) RiskWeight() (*big.Int, error) {
	return _AgentRegistry.Contract.RiskWeight(&_AgentRegistry.CallOpts)
}

// RiskWeight is a free data retrieval call binding the contract method 0x632b6b11.
//
// Solidity: function riskWeight() view returns(uint256)
func (_AgentRegistry *AgentRegistryCallerSession) RiskWeight() (*big.Int, error) {
	return _AgentRegistry.Contract.RiskWeight(&_AgentRegistry.CallOpts)
}

// Register is a paid mutator transaction binding the contract method 0x4d5f1cab.
//
// Solidity: function Register((address,uint256,uint256) agent, string agentCardURI) returns()
func (_AgentRegistry *AgentRegistryTransactor) Register(opts *bind.TransactOpts, agent AgentRegistryAgent, agentCardURI string) (*types.Transaction, error) {
	return _AgentRegistry.contract.Transact(opts, "Register", agent, agentCardURI)
}

// Register is a paid mutator transaction binding the contract method 0x4d5f1cab.
//
// Solidity: function Register((address,uint256,uint256) agent, string agentCardURI) returns()
func (_AgentRegistry *AgentRegistrySession) Register(agent AgentRegistryAgent, agentCardURI string) (*types.Transaction, error) {
	return _AgentRegistry.Contract.Register(&_AgentRegistry.TransactOpts, agent, agentCardURI)
}

// Register is a paid mutator transaction binding the contract method 0x4d5f1cab.
//
// Solidity: function Register((address,uint256,uint256) agent, string agentCardURI) returns()
func (_AgentRegistry *AgentRegistryTransactorSession) Register(agent AgentRegistryAgent, agentCardURI string) (*types.Transaction, error) {
	return _AgentRegistry.Contract.Register(&_AgentRegistry.TransactOpts, agent, agentCardURI)
}

// SetWeights is a paid mutator transaction binding the contract method 0xef6ffef2.
//
// Solidity: function setWeights(uint256 _riskWeight, uint256 _anomalyWeight) returns()
func (_AgentRegistry *AgentRegistryTransactor) SetWeights(opts *bind.TransactOpts, _riskWeight *big.Int, _anomalyWeight *big.Int) (*types.Transaction, error) {
	return _AgentRegistry.contract.Transact(opts, "setWeights", _riskWeight, _anomalyWeight)
}

// SetWeights is a paid mutator transaction binding the contract method 0xef6ffef2.
//
// Solidity: function setWeights(uint256 _riskWeight, uint256 _anomalyWeight) returns()
func (_AgentRegistry *AgentRegistrySession) SetWeights(_riskWeight *big.Int, _anomalyWeight *big.Int) (*types.Transaction, error) {
	return _AgentRegistry.Contract.SetWeights(&_AgentRegistry.TransactOpts, _riskWeight, _anomalyWeight)
}

// SetWeights is a paid mutator transaction binding the contract method 0xef6ffef2.
//
// Solidity: function setWeights(uint256 _riskWeight, uint256 _anomalyWeight) returns()
func (_AgentRegistry *AgentRegistryTransactorSession) SetWeights(_riskWeight *big.Int, _anomalyWeight *big.Int) (*types.Transaction, error) {
	return _AgentRegistry.Contract.SetWeights(&_AgentRegistry.TransactOpts, _riskWeight, _anomalyWeight)
}

// AgentRegistryAgentRegisteredIterator is returned from FilterAgentRegistered and is used to iterate over the raw logs and unpacked data for AgentRegistered events raised by the AgentRegistry contract.
type AgentRegistryAgentRegisteredIterator struct {
	Event *AgentRegistryAgentRegistered // Event containing the contract specifics and raw log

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
func (it *AgentRegistryAgentRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AgentRegistryAgentRegistered)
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
		it.Event = new(AgentRegistryAgentRegistered)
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
func (it *AgentRegistryAgentRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AgentRegistryAgentRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AgentRegistryAgentRegistered represents a AgentRegistered event raised by the AgentRegistry contract.
type AgentRegistryAgentRegistered struct {
	Agent        common.Address
	Score        *big.Int
	AgentCardURI string
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterAgentRegistered is a free log retrieval operation binding the contract event 0x77284e1a75d149ef26161b755b08a0af1ea0723010e19e79bce5626d693581f8.
//
// Solidity: event AgentRegistered(address indexed agent, uint256 score, string agentCardURI)
func (_AgentRegistry *AgentRegistryFilterer) FilterAgentRegistered(opts *bind.FilterOpts, agent []common.Address) (*AgentRegistryAgentRegisteredIterator, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	logs, sub, err := _AgentRegistry.contract.FilterLogs(opts, "AgentRegistered", agentRule)
	if err != nil {
		return nil, err
	}
	return &AgentRegistryAgentRegisteredIterator{contract: _AgentRegistry.contract, event: "AgentRegistered", logs: logs, sub: sub}, nil
}

// WatchAgentRegistered is a free log subscription operation binding the contract event 0x77284e1a75d149ef26161b755b08a0af1ea0723010e19e79bce5626d693581f8.
//
// Solidity: event AgentRegistered(address indexed agent, uint256 score, string agentCardURI)
func (_AgentRegistry *AgentRegistryFilterer) WatchAgentRegistered(opts *bind.WatchOpts, sink chan<- *AgentRegistryAgentRegistered, agent []common.Address) (event.Subscription, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	logs, sub, err := _AgentRegistry.contract.WatchLogs(opts, "AgentRegistered", agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AgentRegistryAgentRegistered)
				if err := _AgentRegistry.contract.UnpackLog(event, "AgentRegistered", log); err != nil {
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

// ParseAgentRegistered is a log parse operation binding the contract event 0x77284e1a75d149ef26161b755b08a0af1ea0723010e19e79bce5626d693581f8.
//
// Solidity: event AgentRegistered(address indexed agent, uint256 score, string agentCardURI)
func (_AgentRegistry *AgentRegistryFilterer) ParseAgentRegistered(log types.Log) (*AgentRegistryAgentRegistered, error) {
	event := new(AgentRegistryAgentRegistered)
	if err := _AgentRegistry.contract.UnpackLog(event, "AgentRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AgentRegistryAgentRejectIterator is returned from FilterAgentReject and is used to iterate over the raw logs and unpacked data for AgentReject events raised by the AgentRegistry contract.
type AgentRegistryAgentRejectIterator struct {
	Event *AgentRegistryAgentReject // Event containing the contract specifics and raw log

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
func (it *AgentRegistryAgentRejectIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AgentRegistryAgentReject)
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
		it.Event = new(AgentRegistryAgentReject)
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
func (it *AgentRegistryAgentRejectIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AgentRegistryAgentRejectIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AgentRegistryAgentReject represents a AgentReject event raised by the AgentRegistry contract.
type AgentRegistryAgentReject struct {
	Agent     common.Address
	RiskScore uint32
	Reason    string
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAgentReject is a free log retrieval operation binding the contract event 0x82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d4552.
//
// Solidity: event AgentReject(address indexed agent, uint32 riskScore, string reason)
func (_AgentRegistry *AgentRegistryFilterer) FilterAgentReject(opts *bind.FilterOpts, agent []common.Address) (*AgentRegistryAgentRejectIterator, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	logs, sub, err := _AgentRegistry.contract.FilterLogs(opts, "AgentReject", agentRule)
	if err != nil {
		return nil, err
	}
	return &AgentRegistryAgentRejectIterator{contract: _AgentRegistry.contract, event: "AgentReject", logs: logs, sub: sub}, nil
}

// WatchAgentReject is a free log subscription operation binding the contract event 0x82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d4552.
//
// Solidity: event AgentReject(address indexed agent, uint32 riskScore, string reason)
func (_AgentRegistry *AgentRegistryFilterer) WatchAgentReject(opts *bind.WatchOpts, sink chan<- *AgentRegistryAgentReject, agent []common.Address) (event.Subscription, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	logs, sub, err := _AgentRegistry.contract.WatchLogs(opts, "AgentReject", agentRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AgentRegistryAgentReject)
				if err := _AgentRegistry.contract.UnpackLog(event, "AgentReject", log); err != nil {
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

// ParseAgentReject is a log parse operation binding the contract event 0x82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d4552.
//
// Solidity: event AgentReject(address indexed agent, uint32 riskScore, string reason)
func (_AgentRegistry *AgentRegistryFilterer) ParseAgentReject(log types.Log) (*AgentRegistryAgentReject, error) {
	event := new(AgentRegistryAgentReject)
	if err := _AgentRegistry.contract.UnpackLog(event, "AgentReject", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
