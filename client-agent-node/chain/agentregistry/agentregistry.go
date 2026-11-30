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
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_maxRiskLevel\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxAnomalyScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxCompositeScore\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_slashRegistry\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"AgentNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"AlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"provided\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"}],\"name\":\"InvalidMLDSAPublicKeyLength\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidMLDSASignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"provided\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"}],\"name\":\"InvalidMLDSASignatureLength\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidWeights\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotSlashRegistry\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"precompile\",\"type\":\"address\"}],\"name\":\"PrecompileFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"agentCardURI\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"mldsaPubKeyHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"mldsaSigHash\",\"type\":\"bytes32\"}],\"name\":\"AgentRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"riskScore\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"reason\",\"type\":\"string\"}],\"name\":\"AgentReject\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"AI_ANOMALY_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"AI_RISK_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"INITIAL_TRUST_SCORE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MLDSA87_PUBKEY_LEN\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MLDSA87_SIG_LEN\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PQC_VERIFY_PRECOMPILE\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"riskScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaPubKeyHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaSigHash\",\"type\":\"bytes32\"}],\"internalType\":\"structAgentRegistry.Agent\",\"name\":\"agent\",\"type\":\"tuple\"},{\"internalType\":\"string\",\"name\":\"agentCardURI\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"mldsaPubKey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"mldsaSignature\",\"type\":\"bytes\"}],\"name\":\"Register\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"agents\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"riskScore\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaPubKeyHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"mldsaSigHash\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"anomalyWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"fetchPrecompileSignals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"level\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"anomalyScore\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"flagged\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agent\",\"type\":\"address\"}],\"name\":\"getLatestAgentTrustScore\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"riskWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_riskWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_anomalyWeight\",\"type\":\"uint256\"}],\"name\":\"setWeights\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"slashRegistry\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"agentAddr\",\"type\":\"address\"}],\"name\":\"slashtrustscore\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"mldsaPubKey\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"mldsaSignature\",\"type\":\"bytes\"}],\"name\":\"verifyMLDSA87\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60803461009f57601f610d2838819003918201601f19168301916001600160401b038311848410176100a35780849260809460405283398101031261009f578051602082015160408301516060909301516001600160a01b03811693919084900361009f57603c600655602860075560018060a01b031992338460015416176001556002556003556004555f5416175f55604051610c7090816100b88239f35b5f80fd5b634e487b7160e01b5f52604160045260245ffdfe604060808152600480361015610013575f80fd5b5f91823560e01c806323cd6cb51461051157806333ef346e146104f45780633d32754f146103ff5780633d95872c146103e057806362ba6f13146103c3578063632b6b11146103a4578063633eb463146103875780636ccad5461461036a578063804b41b5146102e257806396e90d60146102c5578063a39ec2a414610289578063a91a36e91461026d578063d202aabd14610241578063e34c9d9a14610197578063ef6ffef2146101355763fd66091e146100cd575f80fd5b346101315760203660031901126101315760a0926001600160a01b03908290826100f5610551565b16815260056020522090815416926001820154926002830154916003840154930154938151958652602086015284015260608301526080820152f35b8280fd5b50903461013157816003193601126101315760015460243592823592916001600160a01b0316330361018a57606461016d85856105cf565b0361017d57505060065560075580f35b5163108cef9d60e31b8152fd5b516330cd747160e01b8152fd5b5034610131576020366003190112610131576101b1610551565b83546001600160a01b0392919083163303610231578216908185526005602052808520928354161561021c57505060020180549091600a8211156102145760091982019182116102015750905580f35b634e487b7160e01b845260119052602483fd5b505081905580f35b51633f0f01a960e11b81529283015250602490fd5b815163b40b230760e01b81528490fd5b838234610269578160031936011261026957905490516001600160a01b039091168152602090f35b5080fd5b8382346102695781600319360112610269576020905160328152f35b8382346102695760203660031901126102695760209160029082906001600160a01b036102b4610551565b168152600585522001549051908152f35b83823461026957816003193601126102695760209051610a018152f35b5090346101315760603660031901126101315767ffffffffffffffff81358181116103665761031490369084016105a1565b9490926024358381116101315761032e90369083016105a1565b939092604435918211610363575091610352602097949261035a96943691016105a1565b9490936109f1565b90519015158152f35b80fd5b8480fd5b838234610269578160031936011261026957602090516112138152f35b83823461026957816003193601126102695760209051610a208152f35b8382346102695781600319360112610269576020906006549051908152f35b83823461026957816003193601126102695760209051610b018152f35b8382346102695781600319360112610269576020906007549051908152f35b503461013157366003190161012081126104f05760a01361013157805167ffffffffffffffff9160a08201838111838210176104dd57815261043f610551565b82526024356020830152604435908201526064356060820152608435608082015260a4358281116103665761047790369085016105a1565b909260c4358181116104d95761049090369087016105a1565b9060e4358381116104d5576104a890369089016105a1565b949093610104359081116104d1576104ce986104c6913691016105a1565b979096610675565b80f35b8980fd5b8880fd5b8680fd5b634e487b7160e01b865260418552602486fd5b8380fd5b83823461026957816003193601126102695760209051610b028152f35b83823461026957602036600319011261026957608090610537610532610551565b610aba565b929390918151948552602085015283015215156060820152f35b600435906001600160a01b038216820361056757565b5f80fd5b90601f8019910116810190811067ffffffffffffffff82111761058d57604052565b634e487b7160e01b5f52604160045260245ffd5b9181601f840112156105675782359167ffffffffffffffff8311610567576020838186019501011161056757565b919082018092116105dc57565b634e487b7160e01b5f52601160045260245ffd5b818102929181159184041417156105dc57565b67ffffffffffffffff811161058d57601f01601f191660200190565b92919261062b82610603565b91610639604051938461056b565b829481845281830111610567578281602093845f960137010152565b908060209392818452848401375f828201840152601f01601f1916010190565b80519198976001600160a01b03979695919490929091908816156109a357878551165f526020966005885260409689885f20541661098857610a2080840361096b5750611213808c0361094e5750846106d1928c9285876109f1565b1561093e57908493929161070160646107116106f38c61070b9b9a5116610aba565b9c91959092600654906105f0565b91600754906105f0565b906105cf565b049763ffffffff91828a11156109355782915b6108d357600254106108715760045489116108055750507f988794f2a6962b4a314037b75a477b59cf27ddd684ff924487c4df5c731b331f98999a926107736107fc959361078193369161061f565b8981519101209b369161061f565b8781519101209360048882019a888c528c88840160328152606085019182526080850192898452808651165f5260058d528a5f209551169d8e6bffffffffffffffffffffffff60a01b875416178655516001860155516002850155516003840155519101556060855197889788528701526060860191610655565b918301520390a3565b9894509a505050507f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d45529650601d935060809583925116978251951685528401528201527f636f6d706f73697465207269736b2073636f72652065786365656465640000006060820152a2565b9894509a505050507f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d45529650601393506080958392511697825195168552840152820152721c9a5cdac81b195d995b08195e18d959591959606a1b6060820152a2565b509894509a505050507f82062aec8df57fae9e662a7041e18605742c1ba0d0b8af8fb3cfc5b6515d4552965060129350608095839251169782519516855284015282015271185a48185b9bdb585b1e48199b1859d9d95960721b6060820152a2565b828a1691610724565b8551620eeb3960e51b8152600490fd5b8b6044918a519163579b6c1d60e11b835260048301526024820152fd5b836044918a51916309142eab60e31b835260048301526024820152fd5b865188516345ed80e960e01b8152908b166004820152602490fd5b60405163d92e233d60e01b8152600490fd5b3d156109df573d906109c682610603565b916109d4604051938461056b565b82523d5f602084013e565b606090565b5190811515820361056757565b610a4e610a2b93610a5c93975f97610a3f8998604051988997602089019d8e63de8f50a160e01b9052606060248b015260848a0191610655565b9060231995868984030160448a0152610655565b92858403016064860152610655565b03601f19810183528261056b565b51610a0193845afa90610a6d6109b5565b91158015610aaf575b610a975750602081805181010312610567576020610a9491016109e4565b90565b602490604051906375c6821d60e11b82526004820152fd5b506020825110610a76565b60409182519160206bffffffffffffffffffffffff198260601b1681850152601484528484019467ffffffffffffffff958581108782111761058d5780825260608601956368e2a75b60e01b87528360648201528051806084830152845f5b828110610c2657505091610b4b606483855f60a481988298010152601f8019910116810103604481018452018261056b565b51610b0197885afa94610b5c6109b5565b95158015610c1c575b610bfc57508085805181010312610567578082860151950151949581519083820194635331383560e01b865260018060a01b03166024830152603260448301526044825260808201908282109082111761058d575f918291845251610b0295865afa92610bd06109b5565b93158015610c12575b610bfc5750808380518101031261056757610bf89183015192016109e4565b9091565b60249151906375c6821d60e11b82526004820152fd5b5081845110610bd9565b5081865110610b65565b80840160a483820151910152018590610b1956fea264697066735822122099e4f227ab154b989a83b36f2800f2b2a81c30ef06e2ac6743cb0d553556e52564736f6c63430008140033",
}

// AgentRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use AgentRegistryMetaData.ABI instead.
var AgentRegistryABI = AgentRegistryMetaData.ABI

// AgentRegistryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use AgentRegistryMetaData.Bin instead.
var AgentRegistryBin = AgentRegistryMetaData.Bin

// DeployAgentRegistry deploys a new Ethereum contract, binding an instance of AgentRegistry to it.
func DeployAgentRegistry(auth *bind.TransactOpts, backend bind.ContractBackend, _maxRiskLevel *big.Int, _maxAnomalyScore *big.Int, _maxCompositeScore *big.Int, _slashRegistry common.Address) (common.Address, *types.Transaction, *AgentRegistry, error) {
	parsed, err := AgentRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(AgentRegistryBin), backend, _maxRiskLevel, _maxAnomalyScore, _maxCompositeScore, _slashRegistry)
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
