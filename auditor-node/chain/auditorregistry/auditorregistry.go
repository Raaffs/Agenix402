// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package auditorregistry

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

// AuditorRegistryAuditSubmission is an auto generated low-level Go binding around an user-defined struct.
type AuditorRegistryAuditSubmission struct {
	Auditor    common.Address
	Score      *big.Int
	Approved   bool
	Confidence *big.Int
}

// AuditorRegistryMetaData contains all meta data concerning the AuditorRegistry contract.
var AuditorRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_txChannel\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"AlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"AuditorNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAuditData\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotTxChannel\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"}],\"name\":\"UnknownAuditMode\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"baseModel\",\"type\":\"string\"}],\"name\":\"AuditorRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldScore\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newScore\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"penalty\",\"type\":\"uint256\"}],\"name\":\"AuditorSlashed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"AuditorStatusUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newTxChannel\",\"type\":\"address\"}],\"name\":\"TxChannelUpdated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"BASE_SLASH\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DEFAULT_TRUST_SCORE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SLASH_PER_ROUND\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MODE_BINARY_CONFIDENCE\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MODE_PREDICTION\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PREDICTION_TOLERANCE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"auditors\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"},{\"internalType\":\"string\",\"name\":\"baseModel\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"getTrustScore\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"getTxSubmissions\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"confidence\",\"type\":\"uint256\"}],\"internalType\":\"structAuditorRegistry.AuditSubmission[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"isActiveAuditor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_baseModel\",\"type\":\"string\"}],\"name\":\"registerAuditor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"setAuditorActive\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_txChannel\",\"type\":\"address\"}],\"name\":\"setTxChannel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"auditorList\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"scores\",\"type\":\"uint256[]\"},{\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"}],\"name\":\"slashscore\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"txChannel\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x608060405234801562000010575f80fd5b506040516200211238038062002112833981810160405281019062000036919062000121565b335f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055505062000151565b5f80fd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f620000eb82620000c0565b9050919050565b620000fd81620000df565b811462000108575f80fd5b50565b5f815190506200011b81620000f2565b92915050565b5f60208284031215620001395762000138620000bc565b5b5f62000148848285016200010b565b91505092915050565b611fb3806200015f5f395ff3fe608060405234801561000f575f80fd5b50600436106100fe575f3560e01c80638da5cb5b11610095578063b7419ee111610064578063b7419ee11461028a578063e09b5adc146102ba578063e1bf7547146102ea578063f007a7ba14610308576100fe565b80638da5cb5b1461021457806399e91c6a146102325780639f02f8f41461024e578063aeed5c1f1461026c576100fe565b80635e09eea1116100d15780635e09eea11461018e57806375b83f2a146101be5780637fc80953146101da57806386c67ccb146101f6576100fe565b80630df4a6ed1461010257806334f9d37914610120578063354f63f41461013e57806347f9aa9f1461015c575b5f80fd5b61010a610324565b604051610117919061137b565b60405180910390f35b610128610328565b60405161013591906113ac565b60405180910390f35b61014661032d565b60405161015391906113ac565b60405180910390f35b61017660048036038101906101719190611430565b610332565b604051610185939291906114ff565b60405180910390f35b6101a860048036038101906101a39190611430565b6103ea565b6040516101b591906113ac565b60405180910390f35b6101d860048036038101906101d39190611430565b610432565b005b6101f460048036038101906101ef919061164e565b61053c565b005b6101fe61084f565b60405161020b919061137b565b60405180910390f35b61021c610854565b6040516102299190611700565b60405180910390f35b61024c60048036038101906102479190611743565b610877565b005b6102566109a9565b60405161026391906113ac565b60405180910390f35b6102746109ae565b60405161028191906113ac565b60405180910390f35b6102a4600480360381019061029f9190611430565b6109b3565b6040516102b19190611781565b60405180910390f35b6102d460048036038101906102cf919061179a565b610a08565b6040516102e191906118ed565b60405180910390f35b6102f2610af7565b6040516102ff9190611700565b60405180910390f35b610322600480360381019061031d9190611a35565b610b1c565b005b5f81565b600a81565b603281565b6002602052805f5260405f205f91509050805f015490806001015f9054906101000a900460ff169080600201805461036990611aa9565b80601f016020809104026020016040519081016040528092919081815260200182805461039590611aa9565b80156103e05780601f106103b7576101008083540402835291602001916103e0565b820191905f5260205f20905b8154815290600101906020018083116103c357829003601f168201915b5050505050905083565b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f01549050919050565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146104b6576040517f30cd747100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508073ffffffffffffffffffffffffffffffffffffffff167f0291374cb91afcd157e43f016d59933f9aff6740878807003623a91e5f126ff260405160405180910390a250565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146105c2576040517f248da6d200000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f8585905090505f8114806105da5750838390508114155b15610611576040517f783b5a5000000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f60ff168260ff161415801561062e5750600160ff168260ff1614155b1561067057816040517f4712e487000000000000000000000000000000000000000000000000000000008152600401610667919061137b565b60405180910390fd5b60035f8881526020019081526020015f205f61068c91906112e2565b5f5b818110156108085760035f8981526020019081526020015f2060405180608001604052808989858181106106c5576106c4611ad9565b5b90506020020160208101906106da9190611430565b73ffffffffffffffffffffffffffffffffffffffff16815260200187878581811061070857610707611ad9565b5b905060200201358152602001603288888681811061072957610728611ad9565b5b9050602002013510151515815260200187878581811061074c5761074b611ad9565b5b90506020020135815250908060018154018082558091505060019003905f5260205f2090600402015f909190919091505f820151815f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550602082015181600101556040820151816002015f6101000a81548160ff021916908315150217905550606082015181600301555050808061080090611b33565b91505061068e565b5060028110156108185750610847565b5f60ff168260ff1603610837576108328787878787610c0c565b610845565b6108448787878787610d5a565b5b505b505050505050565b600181565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146108fb576040517f30cd747100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f60025f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20905081816001015f6101000a81548160ff0219169083151502179055508273ffffffffffffffffffffffffffffffffffffffff167ff8d5bebae2fcad80cb807994292a852e618522687b296b1324542bd793ff1dc78360405161099c9190611781565b60405180910390a2505050565b600a81565b602381565b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f206001015f9054906101000a900460ff169050919050565b606060035f8381526020019081526020015f20805480602002602001604051908101604052809291908181526020015f905b82821015610aec578382905f5260205f2090600402016040518060800160405290815f82015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200160018201548152602001600282015f9054906101000a900460ff1615151515815260200160038201548152505081526020019060010190610a3a565b505050509050919050565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6040518060600160405280603281526020016001151581526020018281525060025f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f820151815f01556020820151816001015f6101000a81548160ff0219169083151502179055506040820151816002019081610bb49190611d17565b509050503373ffffffffffffffffffffffffffffffffffffffff167fbe2314ca7d7ab70ff53ebdbccb6467ee9b37b1ebf5ea600ed5f5608623244100603283604051610c01929190611de6565b60405180910390a250565b5f610c178383610faf565b90505f8383905090505f5b81811015610d50575f83868684818110610c3f57610c3e611ad9565b5b9050602002013511610c7557858583818110610c5e57610c5d611ad9565b5b9050602002013584610c709190611e14565b610c9b565b83868684818110610c8957610c88611ad9565b5b90506020020135610c9a9190611e14565b5b9050600a8111610cab5750610d3d565b5f600a82610cb99190611e14565b90505f600a80610cc99190611e47565b8283600a610cd79190611e47565b610ce19190611e47565b610ceb9190611eb5565b90505f8103610cf957600190505b6023811115610d0757602390505b610d398b8b8b87818110610d1e57610d1d611ad9565b5b9050602002016020810190610d339190611430565b8361121a565b5050505b8080610d4890611b33565b915050610c22565b5050505050505050565b5f8282905090505f805b82811015610daf576032858583818110610d8157610d80611ad9565b5b9050602002013510610d9c578180610d9890611b33565b9250505b8080610da790611b33565b915050610d64565b505f82600283610dbf9190611e47565b101590505f610dce8686610faf565b90505f5b84811015610fa3575f6032888884818110610df057610def611ad9565b5b90506020020135101590505f84151582151514610e9f575f60328a8a86818110610e1d57610e1c611ad9565b5b905060200201351015610e5557898985818110610e3d57610e3c611ad9565b5b905060200201356064610e509190611e14565b610e70565b898985818110610e6857610e67611ad9565b5b905060200201355b9050606481600a610e819190611e47565b610e8b9190611eb5565b600a610e979190611ee5565b915050610f45565b5f848a8a86818110610eb457610eb3611ad9565b5b9050602002013511610eea57898985818110610ed357610ed2611ad9565b5b9050602002013585610ee59190611e14565b610f10565b848a8a86818110610efe57610efd611ad9565b5b90506020020135610f0f9190611e14565b5b90506019811115610f43576032601982610f2a9190611e14565b600a610f369190611e47565b610f409190611eb5565b91505b505b6023811115610f5357602390505b5f811115610f8e57610f8d8c8c8c86818110610f7257610f71611ad9565b5b9050602002016020810190610f879190611430565b8361121a565b5b50508080610f9b90611b33565b915050610dd2565b50505050505050505050565b5f808383905090505f8167ffffffffffffffff811115610fd257610fd1611911565b5b6040519080825280602002602001820160405280156110005781602001602082028036833780820191505090505b5090505f5b82811015611059578585828181106110205761101f611ad9565b5b9050602002013582828151811061103a57611039611ad9565b5b602002602001018181525050808061105190611b33565b915050611005565b505f5b8281101561115a575f6001826110729190611ee5565b90505b83811015611146578282815181106110905761108f611ad9565b5b60200260200101518382815181106110ab576110aa611ad9565b5b60200260200101511015611133575f8383815181106110cd576110cc611ad9565b5b602002602001015190508382815181106110ea576110e9611ad9565b5b602002602001015184848151811061110557611104611ad9565b5b6020026020010181815250508084838151811061112557611124611ad9565b5b602002602001018181525050505b808061113e90611b33565b915050611075565b50808061115290611b33565b91505061105c565b50600160028361116a9190611f18565b0361119f578060028361117d9190611eb5565b8151811061118e5761118d611ad9565b5b602002602001015192505050611214565b6002816002846111af9190611eb5565b815181106111c0576111bf611ad9565b5b60200260200101518260016002866111d89190611eb5565b6111e29190611e14565b815181106111f3576111f2611ad9565b5b60200260200101516112059190611ee5565b61120f9190611eb5565b925050505b92915050565b5f60025f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2090505f815f015490505f8184101561127b5783826112769190611e14565b61127d565b5f5b905080835f01819055508473ffffffffffffffffffffffffffffffffffffffff16867fb6acb6e4be6bf141a0c593b98c7f1eb3937938da6b83b4b6c6d9be410870b7048484886040516112d293929190611f48565b60405180910390a3505050505050565b5080545f8255600402905f5260205f20908101906113009190611303565b50565b5b8082111561135c575f8082015f6101000a81549073ffffffffffffffffffffffffffffffffffffffff0219169055600182015f9055600282015f6101000a81549060ff0219169055600382015f905550600401611304565b5090565b5f60ff82169050919050565b61137581611360565b82525050565b5f60208201905061138e5f83018461136c565b92915050565b5f819050919050565b6113a681611394565b82525050565b5f6020820190506113bf5f83018461139d565b92915050565b5f604051905090565b5f80fd5b5f80fd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f6113ff826113d6565b9050919050565b61140f816113f5565b8114611419575f80fd5b50565b5f8135905061142a81611406565b92915050565b5f60208284031215611445576114446113ce565b5b5f6114528482850161141c565b91505092915050565b5f8115159050919050565b61146f8161145b565b82525050565b5f81519050919050565b5f82825260208201905092915050565b5f5b838110156114ac578082015181840152602081019050611491565b5f8484015250505050565b5f601f19601f8301169050919050565b5f6114d182611475565b6114db818561147f565b93506114eb81856020860161148f565b6114f4816114b7565b840191505092915050565b5f6060820190506115125f83018661139d565b61151f6020830185611466565b818103604083015261153181846114c7565b9050949350505050565b5f819050919050565b61154d8161153b565b8114611557575f80fd5b50565b5f8135905061156881611544565b92915050565b5f80fd5b5f80fd5b5f80fd5b5f8083601f84011261158f5761158e61156e565b5b8235905067ffffffffffffffff8111156115ac576115ab611572565b5b6020830191508360208202830111156115c8576115c7611576565b5b9250929050565b5f8083601f8401126115e4576115e361156e565b5b8235905067ffffffffffffffff81111561160157611600611572565b5b60208301915083602082028301111561161d5761161c611576565b5b9250929050565b61162d81611360565b8114611637575f80fd5b50565b5f8135905061164881611624565b92915050565b5f805f805f8060808789031215611668576116676113ce565b5b5f61167589828a0161155a565b965050602087013567ffffffffffffffff811115611696576116956113d2565b5b6116a289828a0161157a565b9550955050604087013567ffffffffffffffff8111156116c5576116c46113d2565b5b6116d189828a016115cf565b935093505060606116e489828a0161163a565b9150509295509295509295565b6116fa816113f5565b82525050565b5f6020820190506117135f8301846116f1565b92915050565b6117228161145b565b811461172c575f80fd5b50565b5f8135905061173d81611719565b92915050565b5f8060408385031215611759576117586113ce565b5b5f6117668582860161141c565b92505060206117778582860161172f565b9150509250929050565b5f6020820190506117945f830184611466565b92915050565b5f602082840312156117af576117ae6113ce565b5b5f6117bc8482850161155a565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b6117f7816113f5565b82525050565b61180681611394565b82525050565b6118158161145b565b82525050565b608082015f82015161182f5f8501826117ee565b50602082015161184260208501826117fd565b506040820151611855604085018261180c565b50606082015161186860608501826117fd565b50505050565b5f611879838361181b565b60808301905092915050565b5f602082019050919050565b5f61189b826117c5565b6118a581856117cf565b93506118b0836117df565b805f5b838110156118e05781516118c7888261186e565b97506118d283611885565b9250506001810190506118b3565b5085935050505092915050565b5f6020820190508181035f8301526119058184611891565b905092915050565b5f80fd5b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b611947826114b7565b810181811067ffffffffffffffff8211171561196657611965611911565b5b80604052505050565b5f6119786113c5565b9050611984828261193e565b919050565b5f67ffffffffffffffff8211156119a3576119a2611911565b5b6119ac826114b7565b9050602081019050919050565b828183375f83830152505050565b5f6119d96119d484611989565b61196f565b9050828152602081018484840111156119f5576119f461190d565b5b611a008482856119b9565b509392505050565b5f82601f830112611a1c57611a1b61156e565b5b8135611a2c8482602086016119c7565b91505092915050565b5f60208284031215611a4a57611a496113ce565b5b5f82013567ffffffffffffffff811115611a6757611a666113d2565b5b611a7384828501611a08565b91505092915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680611ac057607f821691505b602082108103611ad357611ad2611a7c565b5b50919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52603260045260245ffd5b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f611b3d82611394565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203611b6f57611b6e611b06565b5b600182019050919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f60088302611bd67fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82611b9b565b611be08683611b9b565b95508019841693508086168417925050509392505050565b5f819050919050565b5f611c1b611c16611c1184611394565b611bf8565b611394565b9050919050565b5f819050919050565b611c3483611c01565b611c48611c4082611c22565b848454611ba7565b825550505050565b5f90565b611c5c611c50565b611c67818484611c2b565b505050565b5b81811015611c8a57611c7f5f82611c54565b600181019050611c6d565b5050565b601f821115611ccf57611ca081611b7a565b611ca984611b8c565b81016020851015611cb8578190505b611ccc611cc485611b8c565b830182611c6c565b50505b505050565b5f82821c905092915050565b5f611cef5f1984600802611cd4565b1980831691505092915050565b5f611d078383611ce0565b9150826002028217905092915050565b611d2082611475565b67ffffffffffffffff811115611d3957611d38611911565b5b611d438254611aa9565b611d4e828285611c8e565b5f60209050601f831160018114611d7f575f8415611d6d578287015190505b611d778582611cfc565b865550611dde565b601f198416611d8d86611b7a565b5f5b82811015611db457848901518255600182019150602085019450602081019050611d8f565b86831015611dd15784890151611dcd601f891682611ce0565b8355505b6001600288020188555050505b505050505050565b5f604082019050611df95f83018561139d565b8181036020830152611e0b81846114c7565b90509392505050565b5f611e1e82611394565b9150611e2983611394565b9250828203905081811115611e4157611e40611b06565b5b92915050565b5f611e5182611394565b9150611e5c83611394565b9250828202611e6a81611394565b91508282048414831517611e8157611e80611b06565b5b5092915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601260045260245ffd5b5f611ebf82611394565b9150611eca83611394565b925082611eda57611ed9611e88565b5b828204905092915050565b5f611eef82611394565b9150611efa83611394565b9250828201905080821115611f1257611f11611b06565b5b92915050565b5f611f2282611394565b9150611f2d83611394565b925082611f3d57611f3c611e88565b5b828206905092915050565b5f606082019050611f5b5f83018661139d565b611f68602083018561139d565b611f75604083018461139d565b94935050505056fea264697066735822122089b60c127661a01f9014399a2e509ecd48b6b1441ae199bf528176fc2d86be3164736f6c63430008140033",
}

// AuditorRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use AuditorRegistryMetaData.ABI instead.
var AuditorRegistryABI = AuditorRegistryMetaData.ABI

// AuditorRegistryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use AuditorRegistryMetaData.Bin instead.
var AuditorRegistryBin = AuditorRegistryMetaData.Bin

// DeployAuditorRegistry deploys a new Ethereum contract, binding an instance of AuditorRegistry to it.
func DeployAuditorRegistry(auth *bind.TransactOpts, backend bind.ContractBackend, _txChannel common.Address) (common.Address, *types.Transaction, *AuditorRegistry, error) {
	parsed, err := AuditorRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(AuditorRegistryBin), backend, _txChannel)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &AuditorRegistry{AuditorRegistryCaller: AuditorRegistryCaller{contract: contract}, AuditorRegistryTransactor: AuditorRegistryTransactor{contract: contract}, AuditorRegistryFilterer: AuditorRegistryFilterer{contract: contract}}, nil
}

// AuditorRegistry is an auto generated Go binding around an Ethereum contract.
type AuditorRegistry struct {
	AuditorRegistryCaller     // Read-only binding to the contract
	AuditorRegistryTransactor // Write-only binding to the contract
	AuditorRegistryFilterer   // Log filterer for contract events
}

// AuditorRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type AuditorRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AuditorRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AuditorRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AuditorRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AuditorRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AuditorRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AuditorRegistrySession struct {
	Contract     *AuditorRegistry  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AuditorRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AuditorRegistryCallerSession struct {
	Contract *AuditorRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// AuditorRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AuditorRegistryTransactorSession struct {
	Contract     *AuditorRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// AuditorRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type AuditorRegistryRaw struct {
	Contract *AuditorRegistry // Generic contract binding to access the raw methods on
}

// AuditorRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AuditorRegistryCallerRaw struct {
	Contract *AuditorRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// AuditorRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AuditorRegistryTransactorRaw struct {
	Contract *AuditorRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAuditorRegistry creates a new instance of AuditorRegistry, bound to a specific deployed contract.
func NewAuditorRegistry(address common.Address, backend bind.ContractBackend) (*AuditorRegistry, error) {
	contract, err := bindAuditorRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AuditorRegistry{AuditorRegistryCaller: AuditorRegistryCaller{contract: contract}, AuditorRegistryTransactor: AuditorRegistryTransactor{contract: contract}, AuditorRegistryFilterer: AuditorRegistryFilterer{contract: contract}}, nil
}

// NewAuditorRegistryCaller creates a new read-only instance of AuditorRegistry, bound to a specific deployed contract.
func NewAuditorRegistryCaller(address common.Address, caller bind.ContractCaller) (*AuditorRegistryCaller, error) {
	contract, err := bindAuditorRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AuditorRegistryCaller{contract: contract}, nil
}

// NewAuditorRegistryTransactor creates a new write-only instance of AuditorRegistry, bound to a specific deployed contract.
func NewAuditorRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*AuditorRegistryTransactor, error) {
	contract, err := bindAuditorRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AuditorRegistryTransactor{contract: contract}, nil
}

// NewAuditorRegistryFilterer creates a new log filterer instance of AuditorRegistry, bound to a specific deployed contract.
func NewAuditorRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*AuditorRegistryFilterer, error) {
	contract, err := bindAuditorRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AuditorRegistryFilterer{contract: contract}, nil
}

// bindAuditorRegistry binds a generic wrapper to an already deployed contract.
func bindAuditorRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AuditorRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AuditorRegistry *AuditorRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AuditorRegistry.Contract.AuditorRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AuditorRegistry *AuditorRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.AuditorRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AuditorRegistry *AuditorRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.AuditorRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AuditorRegistry *AuditorRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AuditorRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AuditorRegistry *AuditorRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AuditorRegistry *AuditorRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.contract.Transact(opts, method, params...)
}

// BASESLASH is a free data retrieval call binding the contract method 0x34f9d379.
//
// Solidity: function BASE_SLASH() view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCaller) BASESLASH(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "BASE_SLASH")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASESLASH is a free data retrieval call binding the contract method 0x34f9d379.
//
// Solidity: function BASE_SLASH() view returns(uint256)
func (_AuditorRegistry *AuditorRegistrySession) BASESLASH() (*big.Int, error) {
	return _AuditorRegistry.Contract.BASESLASH(&_AuditorRegistry.CallOpts)
}

// BASESLASH is a free data retrieval call binding the contract method 0x34f9d379.
//
// Solidity: function BASE_SLASH() view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCallerSession) BASESLASH() (*big.Int, error) {
	return _AuditorRegistry.Contract.BASESLASH(&_AuditorRegistry.CallOpts)
}

// DEFAULTTRUSTSCORE is a free data retrieval call binding the contract method 0x354f63f4.
//
// Solidity: function DEFAULT_TRUST_SCORE() view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCaller) DEFAULTTRUSTSCORE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "DEFAULT_TRUST_SCORE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DEFAULTTRUSTSCORE is a free data retrieval call binding the contract method 0x354f63f4.
//
// Solidity: function DEFAULT_TRUST_SCORE() view returns(uint256)
func (_AuditorRegistry *AuditorRegistrySession) DEFAULTTRUSTSCORE() (*big.Int, error) {
	return _AuditorRegistry.Contract.DEFAULTTRUSTSCORE(&_AuditorRegistry.CallOpts)
}

// DEFAULTTRUSTSCORE is a free data retrieval call binding the contract method 0x354f63f4.
//
// Solidity: function DEFAULT_TRUST_SCORE() view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCallerSession) DEFAULTTRUSTSCORE() (*big.Int, error) {
	return _AuditorRegistry.Contract.DEFAULTTRUSTSCORE(&_AuditorRegistry.CallOpts)
}

// MAXSLASHPERROUND is a free data retrieval call binding the contract method 0xaeed5c1f.
//
// Solidity: function MAX_SLASH_PER_ROUND() view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCaller) MAXSLASHPERROUND(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "MAX_SLASH_PER_ROUND")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXSLASHPERROUND is a free data retrieval call binding the contract method 0xaeed5c1f.
//
// Solidity: function MAX_SLASH_PER_ROUND() view returns(uint256)
func (_AuditorRegistry *AuditorRegistrySession) MAXSLASHPERROUND() (*big.Int, error) {
	return _AuditorRegistry.Contract.MAXSLASHPERROUND(&_AuditorRegistry.CallOpts)
}

// MAXSLASHPERROUND is a free data retrieval call binding the contract method 0xaeed5c1f.
//
// Solidity: function MAX_SLASH_PER_ROUND() view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCallerSession) MAXSLASHPERROUND() (*big.Int, error) {
	return _AuditorRegistry.Contract.MAXSLASHPERROUND(&_AuditorRegistry.CallOpts)
}

// MODEBINARYCONFIDENCE is a free data retrieval call binding the contract method 0x86c67ccb.
//
// Solidity: function MODE_BINARY_CONFIDENCE() view returns(uint8)
func (_AuditorRegistry *AuditorRegistryCaller) MODEBINARYCONFIDENCE(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "MODE_BINARY_CONFIDENCE")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// MODEBINARYCONFIDENCE is a free data retrieval call binding the contract method 0x86c67ccb.
//
// Solidity: function MODE_BINARY_CONFIDENCE() view returns(uint8)
func (_AuditorRegistry *AuditorRegistrySession) MODEBINARYCONFIDENCE() (uint8, error) {
	return _AuditorRegistry.Contract.MODEBINARYCONFIDENCE(&_AuditorRegistry.CallOpts)
}

// MODEBINARYCONFIDENCE is a free data retrieval call binding the contract method 0x86c67ccb.
//
// Solidity: function MODE_BINARY_CONFIDENCE() view returns(uint8)
func (_AuditorRegistry *AuditorRegistryCallerSession) MODEBINARYCONFIDENCE() (uint8, error) {
	return _AuditorRegistry.Contract.MODEBINARYCONFIDENCE(&_AuditorRegistry.CallOpts)
}

// MODEPREDICTION is a free data retrieval call binding the contract method 0x0df4a6ed.
//
// Solidity: function MODE_PREDICTION() view returns(uint8)
func (_AuditorRegistry *AuditorRegistryCaller) MODEPREDICTION(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "MODE_PREDICTION")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// MODEPREDICTION is a free data retrieval call binding the contract method 0x0df4a6ed.
//
// Solidity: function MODE_PREDICTION() view returns(uint8)
func (_AuditorRegistry *AuditorRegistrySession) MODEPREDICTION() (uint8, error) {
	return _AuditorRegistry.Contract.MODEPREDICTION(&_AuditorRegistry.CallOpts)
}

// MODEPREDICTION is a free data retrieval call binding the contract method 0x0df4a6ed.
//
// Solidity: function MODE_PREDICTION() view returns(uint8)
func (_AuditorRegistry *AuditorRegistryCallerSession) MODEPREDICTION() (uint8, error) {
	return _AuditorRegistry.Contract.MODEPREDICTION(&_AuditorRegistry.CallOpts)
}

// PREDICTIONTOLERANCE is a free data retrieval call binding the contract method 0x9f02f8f4.
//
// Solidity: function PREDICTION_TOLERANCE() view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCaller) PREDICTIONTOLERANCE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "PREDICTION_TOLERANCE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PREDICTIONTOLERANCE is a free data retrieval call binding the contract method 0x9f02f8f4.
//
// Solidity: function PREDICTION_TOLERANCE() view returns(uint256)
func (_AuditorRegistry *AuditorRegistrySession) PREDICTIONTOLERANCE() (*big.Int, error) {
	return _AuditorRegistry.Contract.PREDICTIONTOLERANCE(&_AuditorRegistry.CallOpts)
}

// PREDICTIONTOLERANCE is a free data retrieval call binding the contract method 0x9f02f8f4.
//
// Solidity: function PREDICTION_TOLERANCE() view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCallerSession) PREDICTIONTOLERANCE() (*big.Int, error) {
	return _AuditorRegistry.Contract.PREDICTIONTOLERANCE(&_AuditorRegistry.CallOpts)
}

// Auditors is a free data retrieval call binding the contract method 0x47f9aa9f.
//
// Solidity: function auditors(address ) view returns(uint256 trustScore, bool active, string baseModel)
func (_AuditorRegistry *AuditorRegistryCaller) Auditors(opts *bind.CallOpts, arg0 common.Address) (struct {
	TrustScore *big.Int
	Active     bool
	BaseModel  string
}, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "auditors", arg0)

	outstruct := new(struct {
		TrustScore *big.Int
		Active     bool
		BaseModel  string
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TrustScore = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Active = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.BaseModel = *abi.ConvertType(out[2], new(string)).(*string)

	return *outstruct, err

}

// Auditors is a free data retrieval call binding the contract method 0x47f9aa9f.
//
// Solidity: function auditors(address ) view returns(uint256 trustScore, bool active, string baseModel)
func (_AuditorRegistry *AuditorRegistrySession) Auditors(arg0 common.Address) (struct {
	TrustScore *big.Int
	Active     bool
	BaseModel  string
}, error) {
	return _AuditorRegistry.Contract.Auditors(&_AuditorRegistry.CallOpts, arg0)
}

// Auditors is a free data retrieval call binding the contract method 0x47f9aa9f.
//
// Solidity: function auditors(address ) view returns(uint256 trustScore, bool active, string baseModel)
func (_AuditorRegistry *AuditorRegistryCallerSession) Auditors(arg0 common.Address) (struct {
	TrustScore *big.Int
	Active     bool
	BaseModel  string
}, error) {
	return _AuditorRegistry.Contract.Auditors(&_AuditorRegistry.CallOpts, arg0)
}

// GetTrustScore is a free data retrieval call binding the contract method 0x5e09eea1.
//
// Solidity: function getTrustScore(address auditor) view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCaller) GetTrustScore(opts *bind.CallOpts, auditor common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "getTrustScore", auditor)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTrustScore is a free data retrieval call binding the contract method 0x5e09eea1.
//
// Solidity: function getTrustScore(address auditor) view returns(uint256)
func (_AuditorRegistry *AuditorRegistrySession) GetTrustScore(auditor common.Address) (*big.Int, error) {
	return _AuditorRegistry.Contract.GetTrustScore(&_AuditorRegistry.CallOpts, auditor)
}

// GetTrustScore is a free data retrieval call binding the contract method 0x5e09eea1.
//
// Solidity: function getTrustScore(address auditor) view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCallerSession) GetTrustScore(auditor common.Address) (*big.Int, error) {
	return _AuditorRegistry.Contract.GetTrustScore(&_AuditorRegistry.CallOpts, auditor)
}

// GetTxSubmissions is a free data retrieval call binding the contract method 0xe09b5adc.
//
// Solidity: function getTxSubmissions(bytes32 txId) view returns((address,uint256,bool,uint256)[])
func (_AuditorRegistry *AuditorRegistryCaller) GetTxSubmissions(opts *bind.CallOpts, txId [32]byte) ([]AuditorRegistryAuditSubmission, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "getTxSubmissions", txId)

	if err != nil {
		return *new([]AuditorRegistryAuditSubmission), err
	}

	out0 := *abi.ConvertType(out[0], new([]AuditorRegistryAuditSubmission)).(*[]AuditorRegistryAuditSubmission)

	return out0, err

}

// GetTxSubmissions is a free data retrieval call binding the contract method 0xe09b5adc.
//
// Solidity: function getTxSubmissions(bytes32 txId) view returns((address,uint256,bool,uint256)[])
func (_AuditorRegistry *AuditorRegistrySession) GetTxSubmissions(txId [32]byte) ([]AuditorRegistryAuditSubmission, error) {
	return _AuditorRegistry.Contract.GetTxSubmissions(&_AuditorRegistry.CallOpts, txId)
}

// GetTxSubmissions is a free data retrieval call binding the contract method 0xe09b5adc.
//
// Solidity: function getTxSubmissions(bytes32 txId) view returns((address,uint256,bool,uint256)[])
func (_AuditorRegistry *AuditorRegistryCallerSession) GetTxSubmissions(txId [32]byte) ([]AuditorRegistryAuditSubmission, error) {
	return _AuditorRegistry.Contract.GetTxSubmissions(&_AuditorRegistry.CallOpts, txId)
}

// IsActiveAuditor is a free data retrieval call binding the contract method 0xb7419ee1.
//
// Solidity: function isActiveAuditor(address auditor) view returns(bool)
func (_AuditorRegistry *AuditorRegistryCaller) IsActiveAuditor(opts *bind.CallOpts, auditor common.Address) (bool, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "isActiveAuditor", auditor)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsActiveAuditor is a free data retrieval call binding the contract method 0xb7419ee1.
//
// Solidity: function isActiveAuditor(address auditor) view returns(bool)
func (_AuditorRegistry *AuditorRegistrySession) IsActiveAuditor(auditor common.Address) (bool, error) {
	return _AuditorRegistry.Contract.IsActiveAuditor(&_AuditorRegistry.CallOpts, auditor)
}

// IsActiveAuditor is a free data retrieval call binding the contract method 0xb7419ee1.
//
// Solidity: function isActiveAuditor(address auditor) view returns(bool)
func (_AuditorRegistry *AuditorRegistryCallerSession) IsActiveAuditor(auditor common.Address) (bool, error) {
	return _AuditorRegistry.Contract.IsActiveAuditor(&_AuditorRegistry.CallOpts, auditor)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AuditorRegistry *AuditorRegistryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AuditorRegistry *AuditorRegistrySession) Owner() (common.Address, error) {
	return _AuditorRegistry.Contract.Owner(&_AuditorRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AuditorRegistry *AuditorRegistryCallerSession) Owner() (common.Address, error) {
	return _AuditorRegistry.Contract.Owner(&_AuditorRegistry.CallOpts)
}

// TxChannel is a free data retrieval call binding the contract method 0xe1bf7547.
//
// Solidity: function txChannel() view returns(address)
func (_AuditorRegistry *AuditorRegistryCaller) TxChannel(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "txChannel")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TxChannel is a free data retrieval call binding the contract method 0xe1bf7547.
//
// Solidity: function txChannel() view returns(address)
func (_AuditorRegistry *AuditorRegistrySession) TxChannel() (common.Address, error) {
	return _AuditorRegistry.Contract.TxChannel(&_AuditorRegistry.CallOpts)
}

// TxChannel is a free data retrieval call binding the contract method 0xe1bf7547.
//
// Solidity: function txChannel() view returns(address)
func (_AuditorRegistry *AuditorRegistryCallerSession) TxChannel() (common.Address, error) {
	return _AuditorRegistry.Contract.TxChannel(&_AuditorRegistry.CallOpts)
}

// RegisterAuditor is a paid mutator transaction binding the contract method 0xf007a7ba.
//
// Solidity: function registerAuditor(string _baseModel) returns()
func (_AuditorRegistry *AuditorRegistryTransactor) RegisterAuditor(opts *bind.TransactOpts, _baseModel string) (*types.Transaction, error) {
	return _AuditorRegistry.contract.Transact(opts, "registerAuditor", _baseModel)
}

// RegisterAuditor is a paid mutator transaction binding the contract method 0xf007a7ba.
//
// Solidity: function registerAuditor(string _baseModel) returns()
func (_AuditorRegistry *AuditorRegistrySession) RegisterAuditor(_baseModel string) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.RegisterAuditor(&_AuditorRegistry.TransactOpts, _baseModel)
}

// RegisterAuditor is a paid mutator transaction binding the contract method 0xf007a7ba.
//
// Solidity: function registerAuditor(string _baseModel) returns()
func (_AuditorRegistry *AuditorRegistryTransactorSession) RegisterAuditor(_baseModel string) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.RegisterAuditor(&_AuditorRegistry.TransactOpts, _baseModel)
}

// SetAuditorActive is a paid mutator transaction binding the contract method 0x99e91c6a.
//
// Solidity: function setAuditorActive(address auditor, bool active) returns()
func (_AuditorRegistry *AuditorRegistryTransactor) SetAuditorActive(opts *bind.TransactOpts, auditor common.Address, active bool) (*types.Transaction, error) {
	return _AuditorRegistry.contract.Transact(opts, "setAuditorActive", auditor, active)
}

// SetAuditorActive is a paid mutator transaction binding the contract method 0x99e91c6a.
//
// Solidity: function setAuditorActive(address auditor, bool active) returns()
func (_AuditorRegistry *AuditorRegistrySession) SetAuditorActive(auditor common.Address, active bool) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.SetAuditorActive(&_AuditorRegistry.TransactOpts, auditor, active)
}

// SetAuditorActive is a paid mutator transaction binding the contract method 0x99e91c6a.
//
// Solidity: function setAuditorActive(address auditor, bool active) returns()
func (_AuditorRegistry *AuditorRegistryTransactorSession) SetAuditorActive(auditor common.Address, active bool) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.SetAuditorActive(&_AuditorRegistry.TransactOpts, auditor, active)
}

// SetTxChannel is a paid mutator transaction binding the contract method 0x75b83f2a.
//
// Solidity: function setTxChannel(address _txChannel) returns()
func (_AuditorRegistry *AuditorRegistryTransactor) SetTxChannel(opts *bind.TransactOpts, _txChannel common.Address) (*types.Transaction, error) {
	return _AuditorRegistry.contract.Transact(opts, "setTxChannel", _txChannel)
}

// SetTxChannel is a paid mutator transaction binding the contract method 0x75b83f2a.
//
// Solidity: function setTxChannel(address _txChannel) returns()
func (_AuditorRegistry *AuditorRegistrySession) SetTxChannel(_txChannel common.Address) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.SetTxChannel(&_AuditorRegistry.TransactOpts, _txChannel)
}

// SetTxChannel is a paid mutator transaction binding the contract method 0x75b83f2a.
//
// Solidity: function setTxChannel(address _txChannel) returns()
func (_AuditorRegistry *AuditorRegistryTransactorSession) SetTxChannel(_txChannel common.Address) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.SetTxChannel(&_AuditorRegistry.TransactOpts, _txChannel)
}

// Slashscore is a paid mutator transaction binding the contract method 0x7fc80953.
//
// Solidity: function slashscore(bytes32 txId, address[] auditorList, uint256[] scores, uint8 mode) returns()
func (_AuditorRegistry *AuditorRegistryTransactor) Slashscore(opts *bind.TransactOpts, txId [32]byte, auditorList []common.Address, scores []*big.Int, mode uint8) (*types.Transaction, error) {
	return _AuditorRegistry.contract.Transact(opts, "slashscore", txId, auditorList, scores, mode)
}

// Slashscore is a paid mutator transaction binding the contract method 0x7fc80953.
//
// Solidity: function slashscore(bytes32 txId, address[] auditorList, uint256[] scores, uint8 mode) returns()
func (_AuditorRegistry *AuditorRegistrySession) Slashscore(txId [32]byte, auditorList []common.Address, scores []*big.Int, mode uint8) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.Slashscore(&_AuditorRegistry.TransactOpts, txId, auditorList, scores, mode)
}

// Slashscore is a paid mutator transaction binding the contract method 0x7fc80953.
//
// Solidity: function slashscore(bytes32 txId, address[] auditorList, uint256[] scores, uint8 mode) returns()
func (_AuditorRegistry *AuditorRegistryTransactorSession) Slashscore(txId [32]byte, auditorList []common.Address, scores []*big.Int, mode uint8) (*types.Transaction, error) {
	return _AuditorRegistry.Contract.Slashscore(&_AuditorRegistry.TransactOpts, txId, auditorList, scores, mode)
}

// AuditorRegistryAuditorRegisteredIterator is returned from FilterAuditorRegistered and is used to iterate over the raw logs and unpacked data for AuditorRegistered events raised by the AuditorRegistry contract.
type AuditorRegistryAuditorRegisteredIterator struct {
	Event *AuditorRegistryAuditorRegistered // Event containing the contract specifics and raw log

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
func (it *AuditorRegistryAuditorRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditorRegistryAuditorRegistered)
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
		it.Event = new(AuditorRegistryAuditorRegistered)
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
func (it *AuditorRegistryAuditorRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditorRegistryAuditorRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditorRegistryAuditorRegistered represents a AuditorRegistered event raised by the AuditorRegistry contract.
type AuditorRegistryAuditorRegistered struct {
	Auditor    common.Address
	TrustScore *big.Int
	BaseModel  string
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAuditorRegistered is a free log retrieval operation binding the contract event 0xbe2314ca7d7ab70ff53ebdbccb6467ee9b37b1ebf5ea600ed5f5608623244100.
//
// Solidity: event AuditorRegistered(address indexed auditor, uint256 trustScore, string baseModel)
func (_AuditorRegistry *AuditorRegistryFilterer) FilterAuditorRegistered(opts *bind.FilterOpts, auditor []common.Address) (*AuditorRegistryAuditorRegisteredIterator, error) {

	var auditorRule []interface{}
	for _, auditorItem := range auditor {
		auditorRule = append(auditorRule, auditorItem)
	}

	logs, sub, err := _AuditorRegistry.contract.FilterLogs(opts, "AuditorRegistered", auditorRule)
	if err != nil {
		return nil, err
	}
	return &AuditorRegistryAuditorRegisteredIterator{contract: _AuditorRegistry.contract, event: "AuditorRegistered", logs: logs, sub: sub}, nil
}

// WatchAuditorRegistered is a free log subscription operation binding the contract event 0xbe2314ca7d7ab70ff53ebdbccb6467ee9b37b1ebf5ea600ed5f5608623244100.
//
// Solidity: event AuditorRegistered(address indexed auditor, uint256 trustScore, string baseModel)
func (_AuditorRegistry *AuditorRegistryFilterer) WatchAuditorRegistered(opts *bind.WatchOpts, sink chan<- *AuditorRegistryAuditorRegistered, auditor []common.Address) (event.Subscription, error) {

	var auditorRule []interface{}
	for _, auditorItem := range auditor {
		auditorRule = append(auditorRule, auditorItem)
	}

	logs, sub, err := _AuditorRegistry.contract.WatchLogs(opts, "AuditorRegistered", auditorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditorRegistryAuditorRegistered)
				if err := _AuditorRegistry.contract.UnpackLog(event, "AuditorRegistered", log); err != nil {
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

// ParseAuditorRegistered is a log parse operation binding the contract event 0xbe2314ca7d7ab70ff53ebdbccb6467ee9b37b1ebf5ea600ed5f5608623244100.
//
// Solidity: event AuditorRegistered(address indexed auditor, uint256 trustScore, string baseModel)
func (_AuditorRegistry *AuditorRegistryFilterer) ParseAuditorRegistered(log types.Log) (*AuditorRegistryAuditorRegistered, error) {
	event := new(AuditorRegistryAuditorRegistered)
	if err := _AuditorRegistry.contract.UnpackLog(event, "AuditorRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditorRegistryAuditorSlashedIterator is returned from FilterAuditorSlashed and is used to iterate over the raw logs and unpacked data for AuditorSlashed events raised by the AuditorRegistry contract.
type AuditorRegistryAuditorSlashedIterator struct {
	Event *AuditorRegistryAuditorSlashed // Event containing the contract specifics and raw log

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
func (it *AuditorRegistryAuditorSlashedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditorRegistryAuditorSlashed)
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
		it.Event = new(AuditorRegistryAuditorSlashed)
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
func (it *AuditorRegistryAuditorSlashedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditorRegistryAuditorSlashedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditorRegistryAuditorSlashed represents a AuditorSlashed event raised by the AuditorRegistry contract.
type AuditorRegistryAuditorSlashed struct {
	TxId     [32]byte
	Auditor  common.Address
	OldScore *big.Int
	NewScore *big.Int
	Penalty  *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterAuditorSlashed is a free log retrieval operation binding the contract event 0xb6acb6e4be6bf141a0c593b98c7f1eb3937938da6b83b4b6c6d9be410870b704.
//
// Solidity: event AuditorSlashed(bytes32 indexed txId, address indexed auditor, uint256 oldScore, uint256 newScore, uint256 penalty)
func (_AuditorRegistry *AuditorRegistryFilterer) FilterAuditorSlashed(opts *bind.FilterOpts, txId [][32]byte, auditor []common.Address) (*AuditorRegistryAuditorSlashedIterator, error) {

	var txIdRule []interface{}
	for _, txIdItem := range txId {
		txIdRule = append(txIdRule, txIdItem)
	}
	var auditorRule []interface{}
	for _, auditorItem := range auditor {
		auditorRule = append(auditorRule, auditorItem)
	}

	logs, sub, err := _AuditorRegistry.contract.FilterLogs(opts, "AuditorSlashed", txIdRule, auditorRule)
	if err != nil {
		return nil, err
	}
	return &AuditorRegistryAuditorSlashedIterator{contract: _AuditorRegistry.contract, event: "AuditorSlashed", logs: logs, sub: sub}, nil
}

// WatchAuditorSlashed is a free log subscription operation binding the contract event 0xb6acb6e4be6bf141a0c593b98c7f1eb3937938da6b83b4b6c6d9be410870b704.
//
// Solidity: event AuditorSlashed(bytes32 indexed txId, address indexed auditor, uint256 oldScore, uint256 newScore, uint256 penalty)
func (_AuditorRegistry *AuditorRegistryFilterer) WatchAuditorSlashed(opts *bind.WatchOpts, sink chan<- *AuditorRegistryAuditorSlashed, txId [][32]byte, auditor []common.Address) (event.Subscription, error) {

	var txIdRule []interface{}
	for _, txIdItem := range txId {
		txIdRule = append(txIdRule, txIdItem)
	}
	var auditorRule []interface{}
	for _, auditorItem := range auditor {
		auditorRule = append(auditorRule, auditorItem)
	}

	logs, sub, err := _AuditorRegistry.contract.WatchLogs(opts, "AuditorSlashed", txIdRule, auditorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditorRegistryAuditorSlashed)
				if err := _AuditorRegistry.contract.UnpackLog(event, "AuditorSlashed", log); err != nil {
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

// ParseAuditorSlashed is a log parse operation binding the contract event 0xb6acb6e4be6bf141a0c593b98c7f1eb3937938da6b83b4b6c6d9be410870b704.
//
// Solidity: event AuditorSlashed(bytes32 indexed txId, address indexed auditor, uint256 oldScore, uint256 newScore, uint256 penalty)
func (_AuditorRegistry *AuditorRegistryFilterer) ParseAuditorSlashed(log types.Log) (*AuditorRegistryAuditorSlashed, error) {
	event := new(AuditorRegistryAuditorSlashed)
	if err := _AuditorRegistry.contract.UnpackLog(event, "AuditorSlashed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditorRegistryAuditorStatusUpdatedIterator is returned from FilterAuditorStatusUpdated and is used to iterate over the raw logs and unpacked data for AuditorStatusUpdated events raised by the AuditorRegistry contract.
type AuditorRegistryAuditorStatusUpdatedIterator struct {
	Event *AuditorRegistryAuditorStatusUpdated // Event containing the contract specifics and raw log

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
func (it *AuditorRegistryAuditorStatusUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditorRegistryAuditorStatusUpdated)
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
		it.Event = new(AuditorRegistryAuditorStatusUpdated)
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
func (it *AuditorRegistryAuditorStatusUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditorRegistryAuditorStatusUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditorRegistryAuditorStatusUpdated represents a AuditorStatusUpdated event raised by the AuditorRegistry contract.
type AuditorRegistryAuditorStatusUpdated struct {
	Auditor common.Address
	Active  bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterAuditorStatusUpdated is a free log retrieval operation binding the contract event 0xf8d5bebae2fcad80cb807994292a852e618522687b296b1324542bd793ff1dc7.
//
// Solidity: event AuditorStatusUpdated(address indexed auditor, bool active)
func (_AuditorRegistry *AuditorRegistryFilterer) FilterAuditorStatusUpdated(opts *bind.FilterOpts, auditor []common.Address) (*AuditorRegistryAuditorStatusUpdatedIterator, error) {

	var auditorRule []interface{}
	for _, auditorItem := range auditor {
		auditorRule = append(auditorRule, auditorItem)
	}

	logs, sub, err := _AuditorRegistry.contract.FilterLogs(opts, "AuditorStatusUpdated", auditorRule)
	if err != nil {
		return nil, err
	}
	return &AuditorRegistryAuditorStatusUpdatedIterator{contract: _AuditorRegistry.contract, event: "AuditorStatusUpdated", logs: logs, sub: sub}, nil
}

// WatchAuditorStatusUpdated is a free log subscription operation binding the contract event 0xf8d5bebae2fcad80cb807994292a852e618522687b296b1324542bd793ff1dc7.
//
// Solidity: event AuditorStatusUpdated(address indexed auditor, bool active)
func (_AuditorRegistry *AuditorRegistryFilterer) WatchAuditorStatusUpdated(opts *bind.WatchOpts, sink chan<- *AuditorRegistryAuditorStatusUpdated, auditor []common.Address) (event.Subscription, error) {

	var auditorRule []interface{}
	for _, auditorItem := range auditor {
		auditorRule = append(auditorRule, auditorItem)
	}

	logs, sub, err := _AuditorRegistry.contract.WatchLogs(opts, "AuditorStatusUpdated", auditorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditorRegistryAuditorStatusUpdated)
				if err := _AuditorRegistry.contract.UnpackLog(event, "AuditorStatusUpdated", log); err != nil {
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

// ParseAuditorStatusUpdated is a log parse operation binding the contract event 0xf8d5bebae2fcad80cb807994292a852e618522687b296b1324542bd793ff1dc7.
//
// Solidity: event AuditorStatusUpdated(address indexed auditor, bool active)
func (_AuditorRegistry *AuditorRegistryFilterer) ParseAuditorStatusUpdated(log types.Log) (*AuditorRegistryAuditorStatusUpdated, error) {
	event := new(AuditorRegistryAuditorStatusUpdated)
	if err := _AuditorRegistry.contract.UnpackLog(event, "AuditorStatusUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AuditorRegistryTxChannelUpdatedIterator is returned from FilterTxChannelUpdated and is used to iterate over the raw logs and unpacked data for TxChannelUpdated events raised by the AuditorRegistry contract.
type AuditorRegistryTxChannelUpdatedIterator struct {
	Event *AuditorRegistryTxChannelUpdated // Event containing the contract specifics and raw log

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
func (it *AuditorRegistryTxChannelUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditorRegistryTxChannelUpdated)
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
		it.Event = new(AuditorRegistryTxChannelUpdated)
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
func (it *AuditorRegistryTxChannelUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditorRegistryTxChannelUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditorRegistryTxChannelUpdated represents a TxChannelUpdated event raised by the AuditorRegistry contract.
type AuditorRegistryTxChannelUpdated struct {
	NewTxChannel common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTxChannelUpdated is a free log retrieval operation binding the contract event 0x0291374cb91afcd157e43f016d59933f9aff6740878807003623a91e5f126ff2.
//
// Solidity: event TxChannelUpdated(address indexed newTxChannel)
func (_AuditorRegistry *AuditorRegistryFilterer) FilterTxChannelUpdated(opts *bind.FilterOpts, newTxChannel []common.Address) (*AuditorRegistryTxChannelUpdatedIterator, error) {

	var newTxChannelRule []interface{}
	for _, newTxChannelItem := range newTxChannel {
		newTxChannelRule = append(newTxChannelRule, newTxChannelItem)
	}

	logs, sub, err := _AuditorRegistry.contract.FilterLogs(opts, "TxChannelUpdated", newTxChannelRule)
	if err != nil {
		return nil, err
	}
	return &AuditorRegistryTxChannelUpdatedIterator{contract: _AuditorRegistry.contract, event: "TxChannelUpdated", logs: logs, sub: sub}, nil
}

// WatchTxChannelUpdated is a free log subscription operation binding the contract event 0x0291374cb91afcd157e43f016d59933f9aff6740878807003623a91e5f126ff2.
//
// Solidity: event TxChannelUpdated(address indexed newTxChannel)
func (_AuditorRegistry *AuditorRegistryFilterer) WatchTxChannelUpdated(opts *bind.WatchOpts, sink chan<- *AuditorRegistryTxChannelUpdated, newTxChannel []common.Address) (event.Subscription, error) {

	var newTxChannelRule []interface{}
	for _, newTxChannelItem := range newTxChannel {
		newTxChannelRule = append(newTxChannelRule, newTxChannelItem)
	}

	logs, sub, err := _AuditorRegistry.contract.WatchLogs(opts, "TxChannelUpdated", newTxChannelRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditorRegistryTxChannelUpdated)
				if err := _AuditorRegistry.contract.UnpackLog(event, "TxChannelUpdated", log); err != nil {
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

// ParseTxChannelUpdated is a log parse operation binding the contract event 0x0291374cb91afcd157e43f016d59933f9aff6740878807003623a91e5f126ff2.
//
// Solidity: event TxChannelUpdated(address indexed newTxChannel)
func (_AuditorRegistry *AuditorRegistryFilterer) ParseTxChannelUpdated(log types.Log) (*AuditorRegistryTxChannelUpdated, error) {
	event := new(AuditorRegistryTxChannelUpdated)
	if err := _AuditorRegistry.contract.UnpackLog(event, "TxChannelUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
