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
	Agent           common.Address
	RiskScore       *big.Int
	TrustScore      *big.Int
	MldsaPubKeyHash [32]byte
	MldsaSigHash    [32]byte
}

// AgentRegistryMetaData contains all meta data concerning the AgentRegistry contract.
var AgentRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_maxRiskLevel\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxAnomalyScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxCompositeScore\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"AgentNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"AlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"provided\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"}],\"name\":\"InvalidMLDSAPublicKeyLength\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidMLDSASignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"provided\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"}],\"name\":\"InvalidMLDSASignatureLength\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidWeights\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotSlashRegistry\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"precompile\",\"type\":\"address\"}],\"name\":\"PrecompileFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"UnauthorizedSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"agentCardURI\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"mldsaPubKeyHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"mldsaSigHash\",\"type\":\"bytes32\"}],\"name\":\"AgentRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"riskScore\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"reason\",\"type\":\"string\"}],\"name\":\"AgentReject\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"AI_ANOMALY_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"AI_RISK_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"INITIAL_TRUST_SCORE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MLDSA87_PUBKEY_LEN\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MLDSA87_SIG_LEN\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"NO_AI_SCORE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PQC_VERIFY_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"riskScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaPubKeyHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaSigHash\",\"type\":\"bytes32\"}],\"internalType\":\"structAgentRegistry.Agent\",\"name\":\"agent\",\"type\":\"tuple\"},{\"internalType\":\"string\",\"name\":\"agentCardURI\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"mldsaPubKey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"mldsaSignature\",\"type\":\"bytes\"}],\"name\":\"Register\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"agents\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"riskScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaPubKeyHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaSigHash\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"aiPrecompilesEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"anomalyWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"fetchPrecompileSignals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"level\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"anomalyScore\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"flagged\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"getLatestAgentTrustScore\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pqcPrecompileEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"riskWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"setAIPrecompilesEnabled\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"setPQCPrecompileEnabled\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"setSlashRegistry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_riskWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_anomalyWeight\",\"type\":\"uint256\"}],\"name\":\"setWeights\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"slashRegistry\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agentAddr\",\"type\":\"address\"}],\"name\":\"slashtrustscore\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"mldsaPubKey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"mldsaSignature\",\"type\":\"bytes\"}],\"name\":\"verifyMLDSA87\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60803461008d57601f610f5b38819003918201601f19168301916001600160401b038311848410176100915780849260609460405283398101031261008d5780516020820151604092830151603c6006556028600755600180546001600160a01b031916331790556002929092556003556004555f805461ffff60a01b1916905551610eb590816100a68239f35b5f80fd5b634e487b7160e01b5f52604160045260245ffdfe6080604081815260049081361015610015575f80fd5b5f92833560e01c9081631d002c77146106955750806323cd6cb5146106555780632fc7ee5b1461063057806333ef346e146106135780633d32754f146105225780633d95872c14610503578063615e4a18146104b057806362ba6f1314610493578063632b6b1114610474578063633eb463146104575780636ccad5461461043a5780637aa71742146104155780637c767624146103cc578063804b41b51461034457806396e90d6014610327578063a39ec2a4146102eb578063a91a36e9146102cf578063d202aabd146102a7578063e0e48e0f14610287578063e34c9d9a146101dd578063ef6ffef21461017b5763fd66091e14610113575f80fd5b346101775760203660031901126101775760a0926001600160a01b039082908261013b6106f1565b16815260056020522090815416926001820154926002830154916003840154930154938151958652602086015284015260608301526080820152f35b8280fd5b50903461017757816003193601126101775760015460243592823592916001600160a01b031633036101d05760646101b3858561076f565b036101c357505060065560075580f35b5163108cef9d60e31b8152fd5b516330cd747160e01b8152fd5b5034610177576020366003190112610177576101f76106f1565b83546001600160a01b0392919083163303610277578216908185526005602052808520928354161561026257505060020180549091600a82111561025a5760091982019182116102475750905580f35b634e487b7160e01b845260119052602483fd5b505081905580f35b51633f0f01a960e11b81529283015250602490fd5b815163b40b230760e01b81528490fd5b8382346102a357816003193601126102a357515f198152602090f35b5080fd5b8382346102a357816003193601126102a357905490516001600160a01b039091168152602090f35b8382346102a357816003193601126102a3576020905160328152f35b8382346102a35760203660031901126102a35760209160029082906001600160a01b036103166106f1565b168152600585522001549051908152f35b8382346102a357816003193601126102a35760209051610a018152f35b5090346101775760603660031901126101775767ffffffffffffffff81358181116103c8576103769036908401610741565b949092602435838111610177576103909036908301610741565b9390926044359182116103c55750916103b460209794926103bc9694369101610741565b949093610bef565b90519015158152f35b80fd5b8480fd5b509034610177576020366003190112610177576103e76106f1565b6001546001600160a01b039391929190841633036101d057505082546001600160a01b031916911617815580f35b8382346102a357816003193601126102a35760ff6020925460a81c1690519015158152f35b8382346102a357816003193601126102a357602090516112138152f35b8382346102a357816003193601126102a35760209051610a208152f35b8382346102a357816003193601126102a3576020906006549051908152f35b8382346102a357816003193601126102a35760209051610b018152f35b509034610177576020366003190112610177578035918215158093036104ff576001546001600160a01b031633036101d0575050815460ff60a81b191660a89190911b60ff60a81b1617815580f35b8380fd5b8382346102a357816003193601126102a3576020906007549051908152f35b503461017757366003190161012081126104ff5760a01361017757805167ffffffffffffffff9160a08201838111838210176106005781526105626106f1565b82526024356020830152604435908201526064356060820152608435608082015260a4358281116103c85761059a9036908501610741565b909260c4358181116105fc576105b39036908701610741565b9060e4358381116105f8576105cb9036908901610741565b949093610104359081116105f4576105f1986105e991369101610741565b979096610815565b80f35b8980fd5b8880fd5b8680fd5b634e487b7160e01b865260418552602486fd5b8382346102a357816003193601126102a35760209051610b028152f35b8382346102a357816003193601126102a35760ff6020925460a01c1690519015158152f35b8382346102a35760203660031901126102a35760809061067b6106766106f1565b610cb8565b929390918151948552602085015283015215156060820152f35b84908434610177576020366003190112610177578035918215158093036104ff576001546001600160a01b031633036106e5575050815460ff60a01b191660a09190911b60ff60a01b1617815580f35b6330cd747160e01b8152fd5b600435906001600160a01b038216820361070757565b5f80fd5b90601f8019910116810190811067ffffffffffffffff82111761072d57604052565b634e487b7160e01b5f52604160045260245ffd5b9181601f840112156107075782359167ffffffffffffffff8311610707576020838186019501011161070757565b9190820180921161077c57565b634e487b7160e01b5f52601160045260245ffd5b8181029291811591840414171561077c57565b67ffffffffffffffff811161072d57601f01601f191660200190565b9291926107cb826107a3565b916107d9604051938461070b565b829481845281830111610707578281602093845f960137010152565b908060209392818452848401375f828201840152601f01601f1916010190565b80516001600160a01b03989597969592939290891615610ba15788825116803303610b83575088825116945f95865260209860058a526040978b8989205416610b6857610a20808303610b4b5750611213611212198e01610b2e57508c8489549b60ff8d60a81c16610b05575b505050508a60ff5f199a60a01c1661095c575b5036906108a1926107bf565b8881519101209936906108b3926107bf565b8781519101209387820198878a528683016032815260608401918c835288608086019489865282875116815260058d52209451169a8b6bffffffffffffffffffffffff60a01b865416178555516001850155516002840155516003830155519060040155835195869586528501606090526060850190610932926107f5565b91830152037f988794f2a6962b4a314037b75a477b59cf27ddd684ff924487c4df5c731b331f91a3565b61098d9950606461099361097561098393885116610cb8565b9e9195909260065490610790565b9160075490610790565b9061076f565b049963ffffffff91828c1115610afc5782915b610a975760025410610a32576004548b116109c35750508a610895565b99509b50505050849350601d9492506080969150967f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d4552975116978251951685528401528201527f636f6d706f73697465207269736b2073636f72652065786365656465640000006060820152a2565b99509b5050505084935060139492506080969150967f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d455297511697825195168552840152820152721c9a5cdac81b195d995b08195e18d959591959606a1b6060820152a2565b5099509b5050505084935060129492506080969150967f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d45529751169782519516855284015282015271185a48185b9bdb585b1e48199b1859d9d95960721b6060820152a2565b828c16916109a6565b610b10938587610bef565b15610b1e575f8c8482610882565b8751620eeb3960e51b8152600490fd5b8d6044918b519163579b6c1d60e11b835260048301526024820152fd5b826044918b51916309142eab60e31b835260048301526024820152fd5b845189516345ed80e960e01b8152908d166004820152602490fd5b6044906040519063aed6208760e01b82523360048301526024820152fd5b60405163d92e233d60e01b8152600490fd5b3d15610bdd573d90610bc4826107a3565b91610bd2604051938461070b565b82523d5f602084013e565b606090565b5190811515820361070757565b610c4c610c2993610c5a93975f97610c3d8998604051988997602089019d8e63de8f50a160e01b9052606060248b015260848a01916107f5565b9060231995868984030160448a01526107f5565b928584030160648601526107f5565b03601f19810183528261070b565b51610a0193845afa90610c6b610bb3565b91158015610cad575b610c955750602081805181010312610707576020610c929101610be2565b90565b602490604051906375c6821d60e11b82526004820152fd5b506020825110610c74565b5f9160ff835460a01c1615610e755760409182519260206bffffffffffffffffffffffff198360601b1681860152601485528185019567ffffffffffffffff9686811088821117610e61578084528160608801976368e2a75b60e01b8952846064820152805180608483015285835b828110610e49575050606482828560a4610d5895829997010152601f8019910116810103604481018452018261070b565b51610b0198895afa95610d69610bb3565b96158015610e3f575b610e0a575082868051810103126103c5578282870151960151959683519083820195635331383560e01b875260018060a01b031660248301526032604483015260448252608082019082821090821117610e2b5782918291865251610b0296875afa93610ddd610bb3565b94158015610e21575b610e0a575082848051810103126103c5575082015191610e069101610be2565b9091565b6024908451906375c6821d60e11b82526004820152fd5b5083855110610de6565b634e487b7160e01b83526041600452602483fd5b5083875110610d72565b8084018083015160a490910152869450879101610d27565b634e487b7160e01b82526041600452602482fd5b5f1992839250829156fea2646970667358221220d04dfc7f8b061ee661ddb45f90ff962f2807183683bf103fcc8ad5fd0fc079ad64736f6c63430008140033",
}

// AgentRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use AgentRegistryMetaData.ABI instead.
var AgentRegistryABI = AgentRegistryMetaData.ABI

// AgentRegistryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use AgentRegistryMetaData.Bin instead.
var AgentRegistryBin = AgentRegistryMetaData.Bin

// DeployAgentRegistry deploys a new Ethereum contract, binding an instance of AgentRegistry to it.
func DeployAgentRegistry(auth *bind.TransactOpts, backend bind.ContractBackend, _maxRiskLevel *big.Int, _maxAnomalyScore *big.Int, _maxCompositeScore *big.Int) (common.Address, *types.Transaction, *AgentRegistry, error) {
	parsed, err := AgentRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(AgentRegistryBin), backend, _maxRiskLevel, _maxAnomalyScore, _maxCompositeScore)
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

// MLDSA87PUBKEYLEN is a free data retrieval call binding the contract method 0x633eb463.
//
// Solidity: function MLDSA87_PUBKEY_LEN() view returns(uint256)
func (_AgentRegistry *AgentRegistryCaller) MLDSA87PUBKEYLEN(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "MLDSA87_PUBKEY_LEN")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MLDSA87PUBKEYLEN is a free data retrieval call binding the contract method 0x633eb463.
//
// Solidity: function MLDSA87_PUBKEY_LEN() view returns(uint256)
func (_AgentRegistry *AgentRegistrySession) MLDSA87PUBKEYLEN() (*big.Int, error) {
	return _AgentRegistry.Contract.MLDSA87PUBKEYLEN(&_AgentRegistry.CallOpts)
}

// MLDSA87PUBKEYLEN is a free data retrieval call binding the contract method 0x633eb463.
//
// Solidity: function MLDSA87_PUBKEY_LEN() view returns(uint256)
func (_AgentRegistry *AgentRegistryCallerSession) MLDSA87PUBKEYLEN() (*big.Int, error) {
	return _AgentRegistry.Contract.MLDSA87PUBKEYLEN(&_AgentRegistry.CallOpts)
}

// MLDSA87SIGLEN is a free data retrieval call binding the contract method 0x6ccad546.
//
// Solidity: function MLDSA87_SIG_LEN() view returns(uint256)
func (_AgentRegistry *AgentRegistryCaller) MLDSA87SIGLEN(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "MLDSA87_SIG_LEN")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MLDSA87SIGLEN is a free data retrieval call binding the contract method 0x6ccad546.
//
// Solidity: function MLDSA87_SIG_LEN() view returns(uint256)
func (_AgentRegistry *AgentRegistrySession) MLDSA87SIGLEN() (*big.Int, error) {
	return _AgentRegistry.Contract.MLDSA87SIGLEN(&_AgentRegistry.CallOpts)
}

// MLDSA87SIGLEN is a free data retrieval call binding the contract method 0x6ccad546.
//
// Solidity: function MLDSA87_SIG_LEN() view returns(uint256)
func (_AgentRegistry *AgentRegistryCallerSession) MLDSA87SIGLEN() (*big.Int, error) {
	return _AgentRegistry.Contract.MLDSA87SIGLEN(&_AgentRegistry.CallOpts)
}

// NOAISCORE is a free data retrieval call binding the contract method 0xe0e48e0f.
//
// Solidity: function NO_AI_SCORE() view returns(uint256)
func (_AgentRegistry *AgentRegistryCaller) NOAISCORE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "NO_AI_SCORE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NOAISCORE is a free data retrieval call binding the contract method 0xe0e48e0f.
//
// Solidity: function NO_AI_SCORE() view returns(uint256)
func (_AgentRegistry *AgentRegistrySession) NOAISCORE() (*big.Int, error) {
	return _AgentRegistry.Contract.NOAISCORE(&_AgentRegistry.CallOpts)
}

// NOAISCORE is a free data retrieval call binding the contract method 0xe0e48e0f.
//
// Solidity: function NO_AI_SCORE() view returns(uint256)
func (_AgentRegistry *AgentRegistryCallerSession) NOAISCORE() (*big.Int, error) {
	return _AgentRegistry.Contract.NOAISCORE(&_AgentRegistry.CallOpts)
}

// PQCVERIFYPRECOMPILE is a free data retrieval call binding the contract method 0x96e90d60.
//
// Solidity: function PQC_VERIFY_PRECOMPILE() view returns(address)
func (_AgentRegistry *AgentRegistryCaller) PQCVERIFYPRECOMPILE(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "PQC_VERIFY_PRECOMPILE")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PQCVERIFYPRECOMPILE is a free data retrieval call binding the contract method 0x96e90d60.
//
// Solidity: function PQC_VERIFY_PRECOMPILE() view returns(address)
func (_AgentRegistry *AgentRegistrySession) PQCVERIFYPRECOMPILE() (common.Address, error) {
	return _AgentRegistry.Contract.PQCVERIFYPRECOMPILE(&_AgentRegistry.CallOpts)
}

// PQCVERIFYPRECOMPILE is a free data retrieval call binding the contract method 0x96e90d60.
//
// Solidity: function PQC_VERIFY_PRECOMPILE() view returns(address)
func (_AgentRegistry *AgentRegistryCallerSession) PQCVERIFYPRECOMPILE() (common.Address, error) {
	return _AgentRegistry.Contract.PQCVERIFYPRECOMPILE(&_AgentRegistry.CallOpts)
}

// Agents is a free data retrieval call binding the contract method 0xfd66091e.
//
// Solidity: function agents(address ) view returns(address agent, uint256 riskScore, uint256 trustScore, bytes32 mldsaPubKeyHash, bytes32 mldsaSigHash)
func (_AgentRegistry *AgentRegistryCaller) Agents(opts *bind.CallOpts, arg0 common.Address) (struct {
	Agent           common.Address
	RiskScore       *big.Int
	TrustScore      *big.Int
	MldsaPubKeyHash [32]byte
	MldsaSigHash    [32]byte
}, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "agents", arg0)

	outstruct := new(struct {
		Agent           common.Address
		RiskScore       *big.Int
		TrustScore      *big.Int
		MldsaPubKeyHash [32]byte
		MldsaSigHash    [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Agent = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.RiskScore = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TrustScore = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.MldsaPubKeyHash = *abi.ConvertType(out[3], new([32]byte)).(*[32]byte)
	outstruct.MldsaSigHash = *abi.ConvertType(out[4], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// Agents is a free data retrieval call binding the contract method 0xfd66091e.
//
// Solidity: function agents(address ) view returns(address agent, uint256 riskScore, uint256 trustScore, bytes32 mldsaPubKeyHash, bytes32 mldsaSigHash)
func (_AgentRegistry *AgentRegistrySession) Agents(arg0 common.Address) (struct {
	Agent           common.Address
	RiskScore       *big.Int
	TrustScore      *big.Int
	MldsaPubKeyHash [32]byte
	MldsaSigHash    [32]byte
}, error) {
	return _AgentRegistry.Contract.Agents(&_AgentRegistry.CallOpts, arg0)
}

// Agents is a free data retrieval call binding the contract method 0xfd66091e.
//
// Solidity: function agents(address ) view returns(address agent, uint256 riskScore, uint256 trustScore, bytes32 mldsaPubKeyHash, bytes32 mldsaSigHash)
func (_AgentRegistry *AgentRegistryCallerSession) Agents(arg0 common.Address) (struct {
	Agent           common.Address
	RiskScore       *big.Int
	TrustScore      *big.Int
	MldsaPubKeyHash [32]byte
	MldsaSigHash    [32]byte
}, error) {
	return _AgentRegistry.Contract.Agents(&_AgentRegistry.CallOpts, arg0)
}

// AiPrecompilesEnabled is a free data retrieval call binding the contract method 0x2fc7ee5b.
//
// Solidity: function aiPrecompilesEnabled() view returns(bool)
func (_AgentRegistry *AgentRegistryCaller) AiPrecompilesEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "aiPrecompilesEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AiPrecompilesEnabled is a free data retrieval call binding the contract method 0x2fc7ee5b.
//
// Solidity: function aiPrecompilesEnabled() view returns(bool)
func (_AgentRegistry *AgentRegistrySession) AiPrecompilesEnabled() (bool, error) {
	return _AgentRegistry.Contract.AiPrecompilesEnabled(&_AgentRegistry.CallOpts)
}

// AiPrecompilesEnabled is a free data retrieval call binding the contract method 0x2fc7ee5b.
//
// Solidity: function aiPrecompilesEnabled() view returns(bool)
func (_AgentRegistry *AgentRegistryCallerSession) AiPrecompilesEnabled() (bool, error) {
	return _AgentRegistry.Contract.AiPrecompilesEnabled(&_AgentRegistry.CallOpts)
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

// PqcPrecompileEnabled is a free data retrieval call binding the contract method 0x7aa71742.
//
// Solidity: function pqcPrecompileEnabled() view returns(bool)
func (_AgentRegistry *AgentRegistryCaller) PqcPrecompileEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "pqcPrecompileEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PqcPrecompileEnabled is a free data retrieval call binding the contract method 0x7aa71742.
//
// Solidity: function pqcPrecompileEnabled() view returns(bool)
func (_AgentRegistry *AgentRegistrySession) PqcPrecompileEnabled() (bool, error) {
	return _AgentRegistry.Contract.PqcPrecompileEnabled(&_AgentRegistry.CallOpts)
}

// PqcPrecompileEnabled is a free data retrieval call binding the contract method 0x7aa71742.
//
// Solidity: function pqcPrecompileEnabled() view returns(bool)
func (_AgentRegistry *AgentRegistryCallerSession) PqcPrecompileEnabled() (bool, error) {
	return _AgentRegistry.Contract.PqcPrecompileEnabled(&_AgentRegistry.CallOpts)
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

// SlashRegistry is a free data retrieval call binding the contract method 0xd202aabd.
//
// Solidity: function slashRegistry() view returns(address)
func (_AgentRegistry *AgentRegistryCaller) SlashRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "slashRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SlashRegistry is a free data retrieval call binding the contract method 0xd202aabd.
//
// Solidity: function slashRegistry() view returns(address)
func (_AgentRegistry *AgentRegistrySession) SlashRegistry() (common.Address, error) {
	return _AgentRegistry.Contract.SlashRegistry(&_AgentRegistry.CallOpts)
}

// SlashRegistry is a free data retrieval call binding the contract method 0xd202aabd.
//
// Solidity: function slashRegistry() view returns(address)
func (_AgentRegistry *AgentRegistryCallerSession) SlashRegistry() (common.Address, error) {
	return _AgentRegistry.Contract.SlashRegistry(&_AgentRegistry.CallOpts)
}

// VerifyMLDSA87 is a free data retrieval call binding the contract method 0x804b41b5.
//
// Solidity: function verifyMLDSA87(bytes mldsaPubKey, bytes message, bytes mldsaSignature) view returns(bool)
func (_AgentRegistry *AgentRegistryCaller) VerifyMLDSA87(opts *bind.CallOpts, mldsaPubKey []byte, message []byte, mldsaSignature []byte) (bool, error) {
	var out []interface{}
	err := _AgentRegistry.contract.Call(opts, &out, "verifyMLDSA87", mldsaPubKey, message, mldsaSignature)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// VerifyMLDSA87 is a free data retrieval call binding the contract method 0x804b41b5.
//
// Solidity: function verifyMLDSA87(bytes mldsaPubKey, bytes message, bytes mldsaSignature) view returns(bool)
func (_AgentRegistry *AgentRegistrySession) VerifyMLDSA87(mldsaPubKey []byte, message []byte, mldsaSignature []byte) (bool, error) {
	return _AgentRegistry.Contract.VerifyMLDSA87(&_AgentRegistry.CallOpts, mldsaPubKey, message, mldsaSignature)
}

// VerifyMLDSA87 is a free data retrieval call binding the contract method 0x804b41b5.
//
// Solidity: function verifyMLDSA87(bytes mldsaPubKey, bytes message, bytes mldsaSignature) view returns(bool)
func (_AgentRegistry *AgentRegistryCallerSession) VerifyMLDSA87(mldsaPubKey []byte, message []byte, mldsaSignature []byte) (bool, error) {
	return _AgentRegistry.Contract.VerifyMLDSA87(&_AgentRegistry.CallOpts, mldsaPubKey, message, mldsaSignature)
}

// Register is a paid mutator transaction binding the contract method 0x3d32754f.
//
// Solidity: function Register((address,uint256,uint256,bytes32,bytes32) agent, string agentCardURI, bytes mldsaPubKey, bytes message, bytes mldsaSignature) returns()
func (_AgentRegistry *AgentRegistryTransactor) Register(opts *bind.TransactOpts, agent AgentRegistryAgent, agentCardURI string, mldsaPubKey []byte, message []byte, mldsaSignature []byte) (*types.Transaction, error) {
	return _AgentRegistry.contract.Transact(opts, "Register", agent, agentCardURI, mldsaPubKey, message, mldsaSignature)
}

// Register is a paid mutator transaction binding the contract method 0x3d32754f.
//
// Solidity: function Register((address,uint256,uint256,bytes32,bytes32) agent, string agentCardURI, bytes mldsaPubKey, bytes message, bytes mldsaSignature) returns()
func (_AgentRegistry *AgentRegistrySession) Register(agent AgentRegistryAgent, agentCardURI string, mldsaPubKey []byte, message []byte, mldsaSignature []byte) (*types.Transaction, error) {
	return _AgentRegistry.Contract.Register(&_AgentRegistry.TransactOpts, agent, agentCardURI, mldsaPubKey, message, mldsaSignature)
}

// Register is a paid mutator transaction binding the contract method 0x3d32754f.
//
// Solidity: function Register((address,uint256,uint256,bytes32,bytes32) agent, string agentCardURI, bytes mldsaPubKey, bytes message, bytes mldsaSignature) returns()
func (_AgentRegistry *AgentRegistryTransactorSession) Register(agent AgentRegistryAgent, agentCardURI string, mldsaPubKey []byte, message []byte, mldsaSignature []byte) (*types.Transaction, error) {
	return _AgentRegistry.Contract.Register(&_AgentRegistry.TransactOpts, agent, agentCardURI, mldsaPubKey, message, mldsaSignature)
}

// SetAIPrecompilesEnabled is a paid mutator transaction binding the contract method 0x1d002c77.
//
// Solidity: function setAIPrecompilesEnabled(bool enabled) returns()
func (_AgentRegistry *AgentRegistryTransactor) SetAIPrecompilesEnabled(opts *bind.TransactOpts, enabled bool) (*types.Transaction, error) {
	return _AgentRegistry.contract.Transact(opts, "setAIPrecompilesEnabled", enabled)
}

// SetAIPrecompilesEnabled is a paid mutator transaction binding the contract method 0x1d002c77.
//
// Solidity: function setAIPrecompilesEnabled(bool enabled) returns()
func (_AgentRegistry *AgentRegistrySession) SetAIPrecompilesEnabled(enabled bool) (*types.Transaction, error) {
	return _AgentRegistry.Contract.SetAIPrecompilesEnabled(&_AgentRegistry.TransactOpts, enabled)
}

// SetAIPrecompilesEnabled is a paid mutator transaction binding the contract method 0x1d002c77.
//
// Solidity: function setAIPrecompilesEnabled(bool enabled) returns()
func (_AgentRegistry *AgentRegistryTransactorSession) SetAIPrecompilesEnabled(enabled bool) (*types.Transaction, error) {
	return _AgentRegistry.Contract.SetAIPrecompilesEnabled(&_AgentRegistry.TransactOpts, enabled)
}

// SetPQCPrecompileEnabled is a paid mutator transaction binding the contract method 0x615e4a18.
//
// Solidity: function setPQCPrecompileEnabled(bool enabled) returns()
func (_AgentRegistry *AgentRegistryTransactor) SetPQCPrecompileEnabled(opts *bind.TransactOpts, enabled bool) (*types.Transaction, error) {
	return _AgentRegistry.contract.Transact(opts, "setPQCPrecompileEnabled", enabled)
}

// SetPQCPrecompileEnabled is a paid mutator transaction binding the contract method 0x615e4a18.
//
// Solidity: function setPQCPrecompileEnabled(bool enabled) returns()
func (_AgentRegistry *AgentRegistrySession) SetPQCPrecompileEnabled(enabled bool) (*types.Transaction, error) {
	return _AgentRegistry.Contract.SetPQCPrecompileEnabled(&_AgentRegistry.TransactOpts, enabled)
}

// SetPQCPrecompileEnabled is a paid mutator transaction binding the contract method 0x615e4a18.
//
// Solidity: function setPQCPrecompileEnabled(bool enabled) returns()
func (_AgentRegistry *AgentRegistryTransactorSession) SetPQCPrecompileEnabled(enabled bool) (*types.Transaction, error) {
	return _AgentRegistry.Contract.SetPQCPrecompileEnabled(&_AgentRegistry.TransactOpts, enabled)
}

// SetSlashRegistry is a paid mutator transaction binding the contract method 0x7c767624.
//
// Solidity: function setSlashRegistry(address addr) returns()
func (_AgentRegistry *AgentRegistryTransactor) SetSlashRegistry(opts *bind.TransactOpts, addr common.Address) (*types.Transaction, error) {
	return _AgentRegistry.contract.Transact(opts, "setSlashRegistry", addr)
}

// SetSlashRegistry is a paid mutator transaction binding the contract method 0x7c767624.
//
// Solidity: function setSlashRegistry(address addr) returns()
func (_AgentRegistry *AgentRegistrySession) SetSlashRegistry(addr common.Address) (*types.Transaction, error) {
	return _AgentRegistry.Contract.SetSlashRegistry(&_AgentRegistry.TransactOpts, addr)
}

// SetSlashRegistry is a paid mutator transaction binding the contract method 0x7c767624.
//
// Solidity: function setSlashRegistry(address addr) returns()
func (_AgentRegistry *AgentRegistryTransactorSession) SetSlashRegistry(addr common.Address) (*types.Transaction, error) {
	return _AgentRegistry.Contract.SetSlashRegistry(&_AgentRegistry.TransactOpts, addr)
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

// Slashtrustscore is a paid mutator transaction binding the contract method 0xe34c9d9a.
//
// Solidity: function slashtrustscore(address agentAddr) returns()
func (_AgentRegistry *AgentRegistryTransactor) Slashtrustscore(opts *bind.TransactOpts, agentAddr common.Address) (*types.Transaction, error) {
	return _AgentRegistry.contract.Transact(opts, "slashtrustscore", agentAddr)
}

// Slashtrustscore is a paid mutator transaction binding the contract method 0xe34c9d9a.
//
// Solidity: function slashtrustscore(address agentAddr) returns()
func (_AgentRegistry *AgentRegistrySession) Slashtrustscore(agentAddr common.Address) (*types.Transaction, error) {
	return _AgentRegistry.Contract.Slashtrustscore(&_AgentRegistry.TransactOpts, agentAddr)
}

// Slashtrustscore is a paid mutator transaction binding the contract method 0xe34c9d9a.
//
// Solidity: function slashtrustscore(address agentAddr) returns()
func (_AgentRegistry *AgentRegistryTransactorSession) Slashtrustscore(agentAddr common.Address) (*types.Transaction, error) {
	return _AgentRegistry.Contract.Slashtrustscore(&_AgentRegistry.TransactOpts, agentAddr)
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
	Agent           common.Address
	Score           *big.Int
	AgentCardURI    string
	MldsaPubKeyHash [32]byte
	MldsaSigHash    [32]byte
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterAgentRegistered is a free log retrieval operation binding the contract event 0x988794f2a6962b4a314037b75a477b59cf27ddd684ff924487c4df5c731b331f.
//
// Solidity: event AgentRegistered(address indexed agent, uint256 score, string agentCardURI, bytes32 indexed mldsaPubKeyHash, bytes32 mldsaSigHash)
func (_AgentRegistry *AgentRegistryFilterer) FilterAgentRegistered(opts *bind.FilterOpts, agent []common.Address, mldsaPubKeyHash [][32]byte) (*AgentRegistryAgentRegisteredIterator, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	var mldsaPubKeyHashRule []interface{}
	for _, mldsaPubKeyHashItem := range mldsaPubKeyHash {
		mldsaPubKeyHashRule = append(mldsaPubKeyHashRule, mldsaPubKeyHashItem)
	}

	logs, sub, err := _AgentRegistry.contract.FilterLogs(opts, "AgentRegistered", agentRule, mldsaPubKeyHashRule)
	if err != nil {
		return nil, err
	}
	return &AgentRegistryAgentRegisteredIterator{contract: _AgentRegistry.contract, event: "AgentRegistered", logs: logs, sub: sub}, nil
}

// WatchAgentRegistered is a free log subscription operation binding the contract event 0x988794f2a6962b4a314037b75a477b59cf27ddd684ff924487c4df5c731b331f.
//
// Solidity: event AgentRegistered(address indexed agent, uint256 score, string agentCardURI, bytes32 indexed mldsaPubKeyHash, bytes32 mldsaSigHash)
func (_AgentRegistry *AgentRegistryFilterer) WatchAgentRegistered(opts *bind.WatchOpts, sink chan<- *AgentRegistryAgentRegistered, agent []common.Address, mldsaPubKeyHash [][32]byte) (event.Subscription, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	var mldsaPubKeyHashRule []interface{}
	for _, mldsaPubKeyHashItem := range mldsaPubKeyHash {
		mldsaPubKeyHashRule = append(mldsaPubKeyHashRule, mldsaPubKeyHashItem)
	}

	logs, sub, err := _AgentRegistry.contract.WatchLogs(opts, "AgentRegistered", agentRule, mldsaPubKeyHashRule)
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

// ParseAgentRegistered is a log parse operation binding the contract event 0x988794f2a6962b4a314037b75a477b59cf27ddd684ff924487c4df5c731b331f.
//
// Solidity: event AgentRegistered(address indexed agent, uint256 score, string agentCardURI, bytes32 indexed mldsaPubKeyHash, bytes32 mldsaSigHash)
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

// IAIAnomalyCheckMetaData contains all meta data concerning the IAIAnomalyCheck contract.
var IAIAnomalyCheckMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"aiAnomalyCheck\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"anomalyScore\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"flagged\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IAIAnomalyCheckABI is the input ABI used to generate the binding from.
// Deprecated: Use IAIAnomalyCheckMetaData.ABI instead.
var IAIAnomalyCheckABI = IAIAnomalyCheckMetaData.ABI

// IAIAnomalyCheck is an auto generated Go binding around an Ethereum contract.
type IAIAnomalyCheck struct {
	IAIAnomalyCheckCaller     // Read-only binding to the contract
	IAIAnomalyCheckTransactor // Write-only binding to the contract
	IAIAnomalyCheckFilterer   // Log filterer for contract events
}

// IAIAnomalyCheckCaller is an auto generated read-only Go binding around an Ethereum contract.
type IAIAnomalyCheckCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAIAnomalyCheckTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IAIAnomalyCheckTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAIAnomalyCheckFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IAIAnomalyCheckFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAIAnomalyCheckSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IAIAnomalyCheckSession struct {
	Contract     *IAIAnomalyCheck  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IAIAnomalyCheckCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IAIAnomalyCheckCallerSession struct {
	Contract *IAIAnomalyCheckCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// IAIAnomalyCheckTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IAIAnomalyCheckTransactorSession struct {
	Contract     *IAIAnomalyCheckTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// IAIAnomalyCheckRaw is an auto generated low-level Go binding around an Ethereum contract.
type IAIAnomalyCheckRaw struct {
	Contract *IAIAnomalyCheck // Generic contract binding to access the raw methods on
}

// IAIAnomalyCheckCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IAIAnomalyCheckCallerRaw struct {
	Contract *IAIAnomalyCheckCaller // Generic read-only contract binding to access the raw methods on
}

// IAIAnomalyCheckTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IAIAnomalyCheckTransactorRaw struct {
	Contract *IAIAnomalyCheckTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIAIAnomalyCheck creates a new instance of IAIAnomalyCheck, bound to a specific deployed contract.
func NewIAIAnomalyCheck(address common.Address, backend bind.ContractBackend) (*IAIAnomalyCheck, error) {
	contract, err := bindIAIAnomalyCheck(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IAIAnomalyCheck{IAIAnomalyCheckCaller: IAIAnomalyCheckCaller{contract: contract}, IAIAnomalyCheckTransactor: IAIAnomalyCheckTransactor{contract: contract}, IAIAnomalyCheckFilterer: IAIAnomalyCheckFilterer{contract: contract}}, nil
}

// NewIAIAnomalyCheckCaller creates a new read-only instance of IAIAnomalyCheck, bound to a specific deployed contract.
func NewIAIAnomalyCheckCaller(address common.Address, caller bind.ContractCaller) (*IAIAnomalyCheckCaller, error) {
	contract, err := bindIAIAnomalyCheck(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IAIAnomalyCheckCaller{contract: contract}, nil
}

// NewIAIAnomalyCheckTransactor creates a new write-only instance of IAIAnomalyCheck, bound to a specific deployed contract.
func NewIAIAnomalyCheckTransactor(address common.Address, transactor bind.ContractTransactor) (*IAIAnomalyCheckTransactor, error) {
	contract, err := bindIAIAnomalyCheck(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IAIAnomalyCheckTransactor{contract: contract}, nil
}

// NewIAIAnomalyCheckFilterer creates a new log filterer instance of IAIAnomalyCheck, bound to a specific deployed contract.
func NewIAIAnomalyCheckFilterer(address common.Address, filterer bind.ContractFilterer) (*IAIAnomalyCheckFilterer, error) {
	contract, err := bindIAIAnomalyCheck(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IAIAnomalyCheckFilterer{contract: contract}, nil
}

// bindIAIAnomalyCheck binds a generic wrapper to an already deployed contract.
func bindIAIAnomalyCheck(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IAIAnomalyCheckMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAIAnomalyCheck *IAIAnomalyCheckRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAIAnomalyCheck.Contract.IAIAnomalyCheckCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAIAnomalyCheck *IAIAnomalyCheckRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAIAnomalyCheck.Contract.IAIAnomalyCheckTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAIAnomalyCheck *IAIAnomalyCheckRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAIAnomalyCheck.Contract.IAIAnomalyCheckTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAIAnomalyCheck *IAIAnomalyCheckCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAIAnomalyCheck.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAIAnomalyCheck *IAIAnomalyCheckTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAIAnomalyCheck.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAIAnomalyCheck *IAIAnomalyCheckTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAIAnomalyCheck.Contract.contract.Transact(opts, method, params...)
}

// AiAnomalyCheck is a free data retrieval call binding the contract method 0x53313835.
//
// Solidity: function aiAnomalyCheck(address account, uint256 amount) view returns(uint256 anomalyScore, bool flagged)
func (_IAIAnomalyCheck *IAIAnomalyCheckCaller) AiAnomalyCheck(opts *bind.CallOpts, account common.Address, amount *big.Int) (struct {
	AnomalyScore *big.Int
	Flagged      bool
}, error) {
	var out []interface{}
	err := _IAIAnomalyCheck.contract.Call(opts, &out, "aiAnomalyCheck", account, amount)

	outstruct := new(struct {
		AnomalyScore *big.Int
		Flagged      bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AnomalyScore = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Flagged = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// AiAnomalyCheck is a free data retrieval call binding the contract method 0x53313835.
//
// Solidity: function aiAnomalyCheck(address account, uint256 amount) view returns(uint256 anomalyScore, bool flagged)
func (_IAIAnomalyCheck *IAIAnomalyCheckSession) AiAnomalyCheck(account common.Address, amount *big.Int) (struct {
	AnomalyScore *big.Int
	Flagged      bool
}, error) {
	return _IAIAnomalyCheck.Contract.AiAnomalyCheck(&_IAIAnomalyCheck.CallOpts, account, amount)
}

// AiAnomalyCheck is a free data retrieval call binding the contract method 0x53313835.
//
// Solidity: function aiAnomalyCheck(address account, uint256 amount) view returns(uint256 anomalyScore, bool flagged)
func (_IAIAnomalyCheck *IAIAnomalyCheckCallerSession) AiAnomalyCheck(account common.Address, amount *big.Int) (struct {
	AnomalyScore *big.Int
	Flagged      bool
}, error) {
	return _IAIAnomalyCheck.Contract.AiAnomalyCheck(&_IAIAnomalyCheck.CallOpts, account, amount)
}

// IAIRiskScoreMetaData contains all meta data concerning the IAIRiskScore contract.
var IAIRiskScoreMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"aiRiskScore\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"level\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IAIRiskScoreABI is the input ABI used to generate the binding from.
// Deprecated: Use IAIRiskScoreMetaData.ABI instead.
var IAIRiskScoreABI = IAIRiskScoreMetaData.ABI

// IAIRiskScore is an auto generated Go binding around an Ethereum contract.
type IAIRiskScore struct {
	IAIRiskScoreCaller     // Read-only binding to the contract
	IAIRiskScoreTransactor // Write-only binding to the contract
	IAIRiskScoreFilterer   // Log filterer for contract events
}

// IAIRiskScoreCaller is an auto generated read-only Go binding around an Ethereum contract.
type IAIRiskScoreCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAIRiskScoreTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IAIRiskScoreTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAIRiskScoreFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IAIRiskScoreFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAIRiskScoreSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IAIRiskScoreSession struct {
	Contract     *IAIRiskScore     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IAIRiskScoreCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IAIRiskScoreCallerSession struct {
	Contract *IAIRiskScoreCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// IAIRiskScoreTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IAIRiskScoreTransactorSession struct {
	Contract     *IAIRiskScoreTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// IAIRiskScoreRaw is an auto generated low-level Go binding around an Ethereum contract.
type IAIRiskScoreRaw struct {
	Contract *IAIRiskScore // Generic contract binding to access the raw methods on
}

// IAIRiskScoreCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IAIRiskScoreCallerRaw struct {
	Contract *IAIRiskScoreCaller // Generic read-only contract binding to access the raw methods on
}

// IAIRiskScoreTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IAIRiskScoreTransactorRaw struct {
	Contract *IAIRiskScoreTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIAIRiskScore creates a new instance of IAIRiskScore, bound to a specific deployed contract.
func NewIAIRiskScore(address common.Address, backend bind.ContractBackend) (*IAIRiskScore, error) {
	contract, err := bindIAIRiskScore(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IAIRiskScore{IAIRiskScoreCaller: IAIRiskScoreCaller{contract: contract}, IAIRiskScoreTransactor: IAIRiskScoreTransactor{contract: contract}, IAIRiskScoreFilterer: IAIRiskScoreFilterer{contract: contract}}, nil
}

// NewIAIRiskScoreCaller creates a new read-only instance of IAIRiskScore, bound to a specific deployed contract.
func NewIAIRiskScoreCaller(address common.Address, caller bind.ContractCaller) (*IAIRiskScoreCaller, error) {
	contract, err := bindIAIRiskScore(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IAIRiskScoreCaller{contract: contract}, nil
}

// NewIAIRiskScoreTransactor creates a new write-only instance of IAIRiskScore, bound to a specific deployed contract.
func NewIAIRiskScoreTransactor(address common.Address, transactor bind.ContractTransactor) (*IAIRiskScoreTransactor, error) {
	contract, err := bindIAIRiskScore(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IAIRiskScoreTransactor{contract: contract}, nil
}

// NewIAIRiskScoreFilterer creates a new log filterer instance of IAIRiskScore, bound to a specific deployed contract.
func NewIAIRiskScoreFilterer(address common.Address, filterer bind.ContractFilterer) (*IAIRiskScoreFilterer, error) {
	contract, err := bindIAIRiskScore(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IAIRiskScoreFilterer{contract: contract}, nil
}

// bindIAIRiskScore binds a generic wrapper to an already deployed contract.
func bindIAIRiskScore(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IAIRiskScoreMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAIRiskScore *IAIRiskScoreRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAIRiskScore.Contract.IAIRiskScoreCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAIRiskScore *IAIRiskScoreRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAIRiskScore.Contract.IAIRiskScoreTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAIRiskScore *IAIRiskScoreRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAIRiskScore.Contract.IAIRiskScoreTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAIRiskScore *IAIRiskScoreCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAIRiskScore.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAIRiskScore *IAIRiskScoreTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAIRiskScore.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAIRiskScore *IAIRiskScoreTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAIRiskScore.Contract.contract.Transact(opts, method, params...)
}

// AiRiskScore is a free data retrieval call binding the contract method 0x68e2a75b.
//
// Solidity: function aiRiskScore(bytes data) view returns(uint256 score, uint256 level)
func (_IAIRiskScore *IAIRiskScoreCaller) AiRiskScore(opts *bind.CallOpts, data []byte) (struct {
	Score *big.Int
	Level *big.Int
}, error) {
	var out []interface{}
	err := _IAIRiskScore.contract.Call(opts, &out, "aiRiskScore", data)

	outstruct := new(struct {
		Score *big.Int
		Level *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Score = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Level = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// AiRiskScore is a free data retrieval call binding the contract method 0x68e2a75b.
//
// Solidity: function aiRiskScore(bytes data) view returns(uint256 score, uint256 level)
func (_IAIRiskScore *IAIRiskScoreSession) AiRiskScore(data []byte) (struct {
	Score *big.Int
	Level *big.Int
}, error) {
	return _IAIRiskScore.Contract.AiRiskScore(&_IAIRiskScore.CallOpts, data)
}

// AiRiskScore is a free data retrieval call binding the contract method 0x68e2a75b.
//
// Solidity: function aiRiskScore(bytes data) view returns(uint256 score, uint256 level)
func (_IAIRiskScore *IAIRiskScoreCallerSession) AiRiskScore(data []byte) (struct {
	Score *big.Int
	Level *big.Int
}, error) {
	return _IAIRiskScore.Contract.AiRiskScore(&_IAIRiskScore.CallOpts, data)
}

// IPQCVerifyMetaData contains all meta data concerning the IPQCVerify contract.
var IPQCVerifyMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"publicKey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"verify\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"valid\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IPQCVerifyABI is the input ABI used to generate the binding from.
// Deprecated: Use IPQCVerifyMetaData.ABI instead.
var IPQCVerifyABI = IPQCVerifyMetaData.ABI

// IPQCVerify is an auto generated Go binding around an Ethereum contract.
type IPQCVerify struct {
	IPQCVerifyCaller     // Read-only binding to the contract
	IPQCVerifyTransactor // Write-only binding to the contract
	IPQCVerifyFilterer   // Log filterer for contract events
}

// IPQCVerifyCaller is an auto generated read-only Go binding around an Ethereum contract.
type IPQCVerifyCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IPQCVerifyTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IPQCVerifyTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IPQCVerifyFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IPQCVerifyFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IPQCVerifySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IPQCVerifySession struct {
	Contract     *IPQCVerify       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IPQCVerifyCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IPQCVerifyCallerSession struct {
	Contract *IPQCVerifyCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// IPQCVerifyTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IPQCVerifyTransactorSession struct {
	Contract     *IPQCVerifyTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// IPQCVerifyRaw is an auto generated low-level Go binding around an Ethereum contract.
type IPQCVerifyRaw struct {
	Contract *IPQCVerify // Generic contract binding to access the raw methods on
}

// IPQCVerifyCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IPQCVerifyCallerRaw struct {
	Contract *IPQCVerifyCaller // Generic read-only contract binding to access the raw methods on
}

// IPQCVerifyTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IPQCVerifyTransactorRaw struct {
	Contract *IPQCVerifyTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIPQCVerify creates a new instance of IPQCVerify, bound to a specific deployed contract.
func NewIPQCVerify(address common.Address, backend bind.ContractBackend) (*IPQCVerify, error) {
	contract, err := bindIPQCVerify(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IPQCVerify{IPQCVerifyCaller: IPQCVerifyCaller{contract: contract}, IPQCVerifyTransactor: IPQCVerifyTransactor{contract: contract}, IPQCVerifyFilterer: IPQCVerifyFilterer{contract: contract}}, nil
}

// NewIPQCVerifyCaller creates a new read-only instance of IPQCVerify, bound to a specific deployed contract.
func NewIPQCVerifyCaller(address common.Address, caller bind.ContractCaller) (*IPQCVerifyCaller, error) {
	contract, err := bindIPQCVerify(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IPQCVerifyCaller{contract: contract}, nil
}

// NewIPQCVerifyTransactor creates a new write-only instance of IPQCVerify, bound to a specific deployed contract.
func NewIPQCVerifyTransactor(address common.Address, transactor bind.ContractTransactor) (*IPQCVerifyTransactor, error) {
	contract, err := bindIPQCVerify(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IPQCVerifyTransactor{contract: contract}, nil
}

// NewIPQCVerifyFilterer creates a new log filterer instance of IPQCVerify, bound to a specific deployed contract.
func NewIPQCVerifyFilterer(address common.Address, filterer bind.ContractFilterer) (*IPQCVerifyFilterer, error) {
	contract, err := bindIPQCVerify(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IPQCVerifyFilterer{contract: contract}, nil
}

// bindIPQCVerify binds a generic wrapper to an already deployed contract.
func bindIPQCVerify(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IPQCVerifyMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IPQCVerify *IPQCVerifyRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IPQCVerify.Contract.IPQCVerifyCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IPQCVerify *IPQCVerifyRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IPQCVerify.Contract.IPQCVerifyTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IPQCVerify *IPQCVerifyRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IPQCVerify.Contract.IPQCVerifyTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IPQCVerify *IPQCVerifyCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IPQCVerify.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IPQCVerify *IPQCVerifyTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IPQCVerify.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IPQCVerify *IPQCVerifyTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IPQCVerify.Contract.contract.Transact(opts, method, params...)
}

// Verify is a free data retrieval call binding the contract method 0xde8f50a1.
//
// Solidity: function verify(bytes publicKey, bytes message, bytes signature) view returns(bool valid)
func (_IPQCVerify *IPQCVerifyCaller) Verify(opts *bind.CallOpts, publicKey []byte, message []byte, signature []byte) (bool, error) {
	var out []interface{}
	err := _IPQCVerify.contract.Call(opts, &out, "verify", publicKey, message, signature)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Verify is a free data retrieval call binding the contract method 0xde8f50a1.
//
// Solidity: function verify(bytes publicKey, bytes message, bytes signature) view returns(bool valid)
func (_IPQCVerify *IPQCVerifySession) Verify(publicKey []byte, message []byte, signature []byte) (bool, error) {
	return _IPQCVerify.Contract.Verify(&_IPQCVerify.CallOpts, publicKey, message, signature)
}

// Verify is a free data retrieval call binding the contract method 0xde8f50a1.
//
// Solidity: function verify(bytes publicKey, bytes message, bytes signature) view returns(bool valid)
func (_IPQCVerify *IPQCVerifyCallerSession) Verify(publicKey []byte, message []byte, signature []byte) (bool, error) {
	return _IPQCVerify.Contract.Verify(&_IPQCVerify.CallOpts, publicKey, message, signature)
}
