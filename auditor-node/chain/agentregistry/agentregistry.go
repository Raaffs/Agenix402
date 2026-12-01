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
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_maxRiskLevel\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxAnomalyScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxCompositeScore\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"AgentNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"AlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"provided\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"}],\"name\":\"InvalidMLDSAPublicKeyLength\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidMLDSASignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"provided\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"}],\"name\":\"InvalidMLDSASignatureLength\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidWeights\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotSlashRegistry\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"precompile\",\"type\":\"address\"}],\"name\":\"PrecompileFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"agentCardURI\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"mldsaPubKeyHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"mldsaSigHash\",\"type\":\"bytes32\"}],\"name\":\"AgentRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"riskScore\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"reason\",\"type\":\"string\"}],\"name\":\"AgentReject\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"AI_ANOMALY_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"AI_RISK_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"INITIAL_TRUST_SCORE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MLDSA87_PUBKEY_LEN\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MLDSA87_SIG_LEN\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PQC_VERIFY_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"riskScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaPubKeyHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaSigHash\",\"type\":\"bytes32\"}],\"internalType\":\"structAgentRegistry.Agent\",\"name\":\"agent\",\"type\":\"tuple\"},{\"internalType\":\"string\",\"name\":\"agentCardURI\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"mldsaPubKey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"mldsaSignature\",\"type\":\"bytes\"}],\"name\":\"Register\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"agents\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"riskScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaPubKeyHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaSigHash\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"anomalyWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"fetchPrecompileSignals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"level\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"anomalyScore\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"flagged\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"getLatestAgentTrustScore\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"riskWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"setSlashRegistry\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_riskWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_anomalyWeight\",\"type\":\"uint256\"}],\"name\":\"setWeights\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"slashRegistry\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agentAddr\",\"type\":\"address\"}],\"name\":\"slashtrustscore\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"mldsaPubKey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"mldsaSignature\",\"type\":\"bytes\"}],\"name\":\"verifyMLDSA87\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60803461008057601f610d5d38819003918201601f19168301916001600160401b03831184841017610084578084926060946040528339810103126100805780516020820151604092830151603c6006556028600755600180546001600160a01b0319163317905560029290925560035560045551610cc490816100998239f35b5f80fd5b634e487b7160e01b5f52604160045260245ffdfe604060808152600480361015610013575f80fd5b5f91823560e01c806323cd6cb51461056557806333ef346e146105485780633d32754f146104535780633d95872c1461043457806362ba6f1314610417578063632b6b11146103f8578063633eb463146103db5780636ccad546146103be5780637c76762414610375578063804b41b5146102ed57806396e90d60146102d0578063a39ec2a414610294578063a91a36e914610278578063d202aabd1461024c578063e34c9d9a146101a2578063ef6ffef2146101405763fd66091e146100d8575f80fd5b3461013c57602036600319011261013c5760a0926001600160a01b03908290826101006105a5565b16815260056020522090815416926001820154926002830154916003840154930154938151958652602086015284015260608301526080820152f35b8280fd5b50903461013c578160031936011261013c5760015460243592823592916001600160a01b031633036101955760646101788585610623565b0361018857505060065560075580f35b5163108cef9d60e31b8152fd5b516330cd747160e01b8152fd5b503461013c57602036600319011261013c576101bc6105a5565b83546001600160a01b039291908316330361023c578216908185526005602052808520928354161561022757505060020180549091600a82111561021f57600919820191821161020c5750905580f35b634e487b7160e01b845260119052602483fd5b505081905580f35b51633f0f01a960e11b81529283015250602490fd5b815163b40b230760e01b81528490fd5b838234610274578160031936011261027457905490516001600160a01b039091168152602090f35b5080fd5b8382346102745781600319360112610274576020905160328152f35b8382346102745760203660031901126102745760209160029082906001600160a01b036102bf6105a5565b168152600585522001549051908152f35b83823461027457816003193601126102745760209051610a018152f35b50903461013c57606036600319011261013c5767ffffffffffffffff81358181116103715761031f90369084016105f5565b94909260243583811161013c5761033990369083016105f5565b93909260443591821161036e57509161035d602097949261036596943691016105f5565b949093610a45565b90519015158152f35b80fd5b8480fd5b50903461013c57602036600319011261013c576103906105a5565b6001546001600160a01b0393919291908416330361019557505082546001600160a01b031916911617815580f35b838234610274578160031936011261027457602090516112138152f35b83823461027457816003193601126102745760209051610a208152f35b8382346102745781600319360112610274576020906006549051908152f35b83823461027457816003193601126102745760209051610b018152f35b8382346102745781600319360112610274576020906007549051908152f35b503461013c57366003190161012081126105445760a01361013c57805167ffffffffffffffff9160a08201838111838210176105315781526104936105a5565b82526024356020830152604435908201526064356060820152608435608082015260a435828111610371576104cb90369085016105f5565b909260c43581811161052d576104e490369087016105f5565b9060e435838111610529576104fc90369089016105f5565b94909361010435908111610525576105229861051a913691016105f5565b9790966106c9565b80f35b8980fd5b8880fd5b8680fd5b634e487b7160e01b865260418552602486fd5b8380fd5b83823461027457816003193601126102745760209051610b028152f35b8382346102745760203660031901126102745760809061058b6105866105a5565b610b0e565b929390918151948552602085015283015215156060820152f35b600435906001600160a01b03821682036105bb57565b5f80fd5b90601f8019910116810190811067ffffffffffffffff8211176105e157604052565b634e487b7160e01b5f52604160045260245ffd5b9181601f840112156105bb5782359167ffffffffffffffff83116105bb57602083818601950101116105bb57565b9190820180921161063057565b634e487b7160e01b5f52601160045260245ffd5b8181029291811591840414171561063057565b67ffffffffffffffff81116105e157601f01601f191660200190565b92919261067f82610657565b9161068d60405193846105bf565b8294818452818301116105bb578281602093845f960137010152565b908060209392818452848401375f828201840152601f01601f1916010190565b80519198976001600160a01b03979695919490929091908816156109f757878551165f526020966005885260409689885f2054166109dc57610a208084036109bf5750611213808c036109a2575084610725928c928587610a45565b1561099257908493929161075560646107656107478c61075f9b9a5116610b0e565b9c9195909260065490610644565b9160075490610644565b90610623565b049763ffffffff91828a11156109895782915b61092757600254106108c55760045489116108595750507f988794f2a6962b4a314037b75a477b59cf27ddd684ff924487c4df5c731b331f98999a926107c761085095936107d5933691610673565b8981519101209b3691610673565b8781519101209360048882019a888c528c88840160328152606085019182526080850192898452808651165f5260058d528a5f209551169d8e6bffffffffffffffffffffffff60a01b8754161786555160018601555160028501555160038401555191015560608551978897885287015260608601916106a9565b918301520390a3565b9894509a505050507f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d45529650601d935060809583925116978251951685528401528201527f636f6d706f73697465207269736b2073636f72652065786365656465640000006060820152a2565b9894509a505050507f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d45529650601393506080958392511697825195168552840152820152721c9a5cdac81b195d995b08195e18d959591959606a1b6060820152a2565b509894509a505050507f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d4552965060129350608095839251169782519516855284015282015271185a48185b9bdb585b1e48199b1859d9d95960721b6060820152a2565b828a1691610778565b8551620eeb3960e51b8152600490fd5b8b6044918a519163579b6c1d60e11b835260048301526024820152fd5b836044918a51916309142eab60e31b835260048301526024820152fd5b865188516345ed80e960e01b8152908b166004820152602490fd5b60405163d92e233d60e01b8152600490fd5b3d15610a33573d90610a1a82610657565b91610a2860405193846105bf565b82523d5f602084013e565b606090565b519081151582036105bb57565b610aa2610a7f93610ab093975f97610a938998604051988997602089019d8e63de8f50a160e01b9052606060248b015260848a01916106a9565b9060231995868984030160448a01526106a9565b928584030160648601526106a9565b03601f1981018352826105bf565b51610a0193845afa90610ac1610a09565b91158015610b03575b610aeb57506020818051810103126105bb576020610ae89101610a38565b90565b602490604051906375c6821d60e11b82526004820152fd5b506020825110610aca565b60409182519160206bffffffffffffffffffffffff198260601b1681850152601484528484019467ffffffffffffffff95858110878211176105e15780825260608601956368e2a75b60e01b87528360648201528051806084830152845f5b828110610c7a57505091610b9f606483855f60a481988298010152601f801991011681010360448101845201826105bf565b51610b0197885afa94610bb0610a09565b95158015610c70575b610c50575080858051810103126105bb578082860151950151949581519083820194635331383560e01b865260018060a01b0316602483015260326044830152604482526080820190828210908211176105e1575f918291845251610b0295865afa92610c24610a09565b93158015610c66575b610c50575080838051810103126105bb57610c4c918301519201610a38565b9091565b60249151906375c6821d60e11b82526004820152fd5b5081845110610c2d565b5081865110610bb9565b80840160a483820151910152018590610b6d56fea2646970667358221220197ff12bc102277250c1def3e2c633acc4116de02e79e4c90ef248c87cfb3f9564736f6c63430008140033",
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
