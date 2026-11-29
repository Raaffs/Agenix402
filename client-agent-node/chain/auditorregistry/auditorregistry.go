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
	Bin: "0x608060405234801562000010575f80fd5b50604051620020e8380380620020e8833981810160405281019062000036919062000121565b335f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055505062000151565b5f80fd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f620000eb82620000c0565b9050919050565b620000fd81620000df565b811462000108575f80fd5b50565b5f815190506200011b81620000f2565b92915050565b5f60208284031215620001395762000138620000bc565b5b5f62000148848285016200010b565b91505092915050565b611f89806200015f5f395ff3fe608060405234801561000f575f80fd5b50600436106100fe575f3560e01c80638da5cb5b11610095578063b7419ee111610064578063b7419ee11461028a578063e09b5adc146102ba578063e1bf7547146102ea578063f007a7ba14610308576100fe565b80638da5cb5b1461021457806399e91c6a146102325780639f02f8f41461024e578063aeed5c1f1461026c576100fe565b80635e09eea1116100d15780635e09eea11461018e57806375b83f2a146101be5780637fc80953146101da57806386c67ccb146101f6576100fe565b80630df4a6ed1461010257806334f9d37914610120578063354f63f41461013e57806347f9aa9f1461015c575b5f80fd5b61010a610324565b6040516101179190611351565b60405180910390f35b610128610328565b6040516101359190611382565b60405180910390f35b61014661032d565b6040516101539190611382565b60405180910390f35b61017660048036038101906101719190611406565b610332565b604051610185939291906114d5565b60405180910390f35b6101a860048036038101906101a39190611406565b6103ea565b6040516101b59190611382565b60405180910390f35b6101d860048036038101906101d39190611406565b610432565b005b6101f460048036038101906101ef9190611624565b61053c565b005b6101fe610849565b60405161020b9190611351565b60405180910390f35b61021c61084e565b60405161022991906116d6565b60405180910390f35b61024c60048036038101906102479190611719565b610871565b005b6102566109a3565b6040516102639190611382565b60405180910390f35b6102746109a8565b6040516102819190611382565b60405180910390f35b6102a4600480360381019061029f9190611406565b6109ad565b6040516102b19190611757565b60405180910390f35b6102d460048036038101906102cf9190611770565b610a02565b6040516102e191906118c3565b60405180910390f35b6102f2610af1565b6040516102ff91906116d6565b60405180910390f35b610322600480360381019061031d9190611a0b565b610b16565b005b5f81565b600a81565b603281565b6002602052805f5260405f205f91509050805f015490806001015f9054906101000a900460ff169080600201805461036990611a7f565b80601f016020809104026020016040519081016040528092919081815260200182805461039590611a7f565b80156103e05780601f106103b7576101008083540402835291602001916103e0565b820191905f5260205f20905b8154815290600101906020018083116103c357829003601f168201915b5050505050905083565b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f01549050919050565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146104b6576040517f30cd747100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508073ffffffffffffffffffffffffffffffffffffffff167f0291374cb91afcd157e43f016d59933f9aff6740878807003623a91e5f126ff260405160405180910390a250565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146105c2576040517f248da6d200000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f8585905090505f8114806105da5750838390508114155b15610611576040517f783b5a5000000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f60ff168260ff161415801561062e5750600160ff168260ff1614155b1561067057816040517f4712e4870000000000000000000000000000000000000000000000000000000081526004016106679190611351565b60405180910390fd5b60035f8881526020019081526020015f205f61068c91906112b8565b5f5b818110156108025760035f8981526020019081526020015f2060405180608001604052808989858181106106c5576106c4611aaf565b5b90506020020160208101906106da9190611406565b73ffffffffffffffffffffffffffffffffffffffff16815260200187878581811061070857610707611aaf565b5b905060200201358152602001603288888681811061072957610728611aaf565b5b9050602002013510151515815260200187878581811061074c5761074b611aaf565b5b90506020020135815250908060018154018082558091505060019003905f5260205f2090600402015f909190919091505f820151815f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550602082015181600101556040820151816002015f6101000a81548160ff021916908315150217905550606082015181600301555050808060010191505061068e565b5060028110156108125750610841565b5f60ff168260ff16036108315761082c8787878787610c06565b61083f565b61083e8787878787610d4e565b5b505b505050505050565b600181565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146108f5576040517f30cd747100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f60025f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20905081816001015f6101000a81548160ff0219169083151502179055508273ffffffffffffffffffffffffffffffffffffffff167ff8d5bebae2fcad80cb807994292a852e618522687b296b1324542bd793ff1dc7836040516109969190611757565b60405180910390a2505050565b600a81565b602381565b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f206001015f9054906101000a900460ff169050919050565b606060035f8381526020019081526020015f20805480602002602001604051908101604052809291908181526020015f905b82821015610ae6578382905f5260205f2090600402016040518060800160405290815f82015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200160018201548152602001600282015f9054906101000a900460ff1615151515815260200160038201548152505081526020019060010190610a34565b505050509050919050565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6040518060600160405280603281526020016001151581526020018281525060025f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f820151815f01556020820151816001015f6101000a81548160ff0219169083151502179055506040820151816002019081610bae9190611c79565b509050503373ffffffffffffffffffffffffffffffffffffffff167fbe2314ca7d7ab70ff53ebdbccb6467ee9b37b1ebf5ea600ed5f5608623244100603283604051610bfb929190611d48565b60405180910390a250565b5f610c118383610f97565b90505f8383905090505f5b81811015610d44575f83868684818110610c3957610c38611aaf565b5b9050602002013511610c6f57858583818110610c5857610c57611aaf565b5b9050602002013584610c6a9190611da3565b610c95565b83868684818110610c8357610c82611aaf565b5b90506020020135610c949190611da3565b5b9050600a8111610ca55750610d37565b5f600a82610cb39190611da3565b90505f600a80610cc39190611dd6565b8283600a610cd19190611dd6565b610cdb9190611dd6565b610ce59190611e44565b90505f8103610cf357600190505b6023811115610d0157602390505b610d338b8b8b87818110610d1857610d17611aaf565b5b9050602002016020810190610d2d9190611406565b836111f0565b5050505b8080600101915050610c1c565b5050505050505050565b5f8282905090505f805b82811015610d9d576032858583818110610d7557610d74611aaf565b5b9050602002013510610d90578180610d8c90611e74565b9250505b8080600101915050610d58565b505f82600283610dad9190611dd6565b101590505f610dbc8686610f97565b90505f5b84811015610f8b575f6032888884818110610dde57610ddd611aaf565b5b90506020020135101590505f84151582151514610e8d575f60328a8a86818110610e0b57610e0a611aaf565b5b905060200201351015610e4357898985818110610e2b57610e2a611aaf565b5b905060200201356064610e3e9190611da3565b610e5e565b898985818110610e5657610e55611aaf565b5b905060200201355b9050606481600a610e6f9190611dd6565b610e799190611e44565b600a610e859190611ebb565b915050610f33565b5f848a8a86818110610ea257610ea1611aaf565b5b9050602002013511610ed857898985818110610ec157610ec0611aaf565b5b9050602002013585610ed39190611da3565b610efe565b848a8a86818110610eec57610eeb611aaf565b5b90506020020135610efd9190611da3565b5b90506019811115610f31576032601982610f189190611da3565b600a610f249190611dd6565b610f2e9190611e44565b91505b505b6023811115610f4157602390505b5f811115610f7c57610f7b8c8c8c86818110610f6057610f5f611aaf565b5b9050602002016020810190610f759190611406565b836111f0565b5b50508080600101915050610dc0565b50505050505050505050565b5f808383905090505f8167ffffffffffffffff811115610fba57610fb96118e7565b5b604051908082528060200260200182016040528015610fe85781602001602082028036833780820191505090505b5090505f5b8281101561103b5785858281811061100857611007611aaf565b5b9050602002013582828151811061102257611021611aaf565b5b6020026020010181815250508080600101915050610fed565b505f5b82811015611130575f6001826110549190611ebb565b90505b838110156111225782828151811061107257611071611aaf565b5b602002602001015183828151811061108d5761108c611aaf565b5b60200260200101511015611115575f8383815181106110af576110ae611aaf565b5b602002602001015190508382815181106110cc576110cb611aaf565b5b60200260200101518484815181106110e7576110e6611aaf565b5b6020026020010181815250508084838151811061110757611106611aaf565b5b602002602001018181525050505b8080600101915050611057565b50808060010191505061103e565b5060016002836111409190611eee565b0361117557806002836111539190611e44565b8151811061116457611163611aaf565b5b6020026020010151925050506111ea565b6002816002846111859190611e44565b8151811061119657611195611aaf565b5b60200260200101518260016002866111ae9190611e44565b6111b89190611da3565b815181106111c9576111c8611aaf565b5b60200260200101516111db9190611ebb565b6111e59190611e44565b925050505b92915050565b5f60025f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2090505f815f015490505f8184101561125157838261124c9190611da3565b611253565b5f5b905080835f01819055508473ffffffffffffffffffffffffffffffffffffffff16867fb6acb6e4be6bf141a0c593b98c7f1eb3937938da6b83b4b6c6d9be410870b7048484886040516112a893929190611f1e565b60405180910390a3505050505050565b5080545f8255600402905f5260205f20908101906112d691906112d9565b50565b5b80821115611332575f8082015f6101000a81549073ffffffffffffffffffffffffffffffffffffffff0219169055600182015f9055600282015f6101000a81549060ff0219169055600382015f9055506004016112da565b5090565b5f60ff82169050919050565b61134b81611336565b82525050565b5f6020820190506113645f830184611342565b92915050565b5f819050919050565b61137c8161136a565b82525050565b5f6020820190506113955f830184611373565b92915050565b5f604051905090565b5f80fd5b5f80fd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f6113d5826113ac565b9050919050565b6113e5816113cb565b81146113ef575f80fd5b50565b5f81359050611400816113dc565b92915050565b5f6020828403121561141b5761141a6113a4565b5b5f611428848285016113f2565b91505092915050565b5f8115159050919050565b61144581611431565b82525050565b5f81519050919050565b5f82825260208201905092915050565b5f5b83811015611482578082015181840152602081019050611467565b5f8484015250505050565b5f601f19601f8301169050919050565b5f6114a78261144b565b6114b18185611455565b93506114c1818560208601611465565b6114ca8161148d565b840191505092915050565b5f6060820190506114e85f830186611373565b6114f5602083018561143c565b8181036040830152611507818461149d565b9050949350505050565b5f819050919050565b61152381611511565b811461152d575f80fd5b50565b5f8135905061153e8161151a565b92915050565b5f80fd5b5f80fd5b5f80fd5b5f8083601f84011261156557611564611544565b5b8235905067ffffffffffffffff81111561158257611581611548565b5b60208301915083602082028301111561159e5761159d61154c565b5b9250929050565b5f8083601f8401126115ba576115b9611544565b5b8235905067ffffffffffffffff8111156115d7576115d6611548565b5b6020830191508360208202830111156115f3576115f261154c565b5b9250929050565b61160381611336565b811461160d575f80fd5b50565b5f8135905061161e816115fa565b92915050565b5f805f805f806080878903121561163e5761163d6113a4565b5b5f61164b89828a01611530565b965050602087013567ffffffffffffffff81111561166c5761166b6113a8565b5b61167889828a01611550565b9550955050604087013567ffffffffffffffff81111561169b5761169a6113a8565b5b6116a789828a016115a5565b935093505060606116ba89828a01611610565b9150509295509295509295565b6116d0816113cb565b82525050565b5f6020820190506116e95f8301846116c7565b92915050565b6116f881611431565b8114611702575f80fd5b50565b5f81359050611713816116ef565b92915050565b5f806040838503121561172f5761172e6113a4565b5b5f61173c858286016113f2565b925050602061174d85828601611705565b9150509250929050565b5f60208201905061176a5f83018461143c565b92915050565b5f60208284031215611785576117846113a4565b5b5f61179284828501611530565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b6117cd816113cb565b82525050565b6117dc8161136a565b82525050565b6117eb81611431565b82525050565b608082015f8201516118055f8501826117c4565b50602082015161181860208501826117d3565b50604082015161182b60408501826117e2565b50606082015161183e60608501826117d3565b50505050565b5f61184f83836117f1565b60808301905092915050565b5f602082019050919050565b5f6118718261179b565b61187b81856117a5565b9350611886836117b5565b805f5b838110156118b657815161189d8882611844565b97506118a88361185b565b925050600181019050611889565b5085935050505092915050565b5f6020820190508181035f8301526118db8184611867565b905092915050565b5f80fd5b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b61191d8261148d565b810181811067ffffffffffffffff8211171561193c5761193b6118e7565b5b80604052505050565b5f61194e61139b565b905061195a8282611914565b919050565b5f67ffffffffffffffff821115611979576119786118e7565b5b6119828261148d565b9050602081019050919050565b828183375f83830152505050565b5f6119af6119aa8461195f565b611945565b9050828152602081018484840111156119cb576119ca6118e3565b5b6119d684828561198f565b509392505050565b5f82601f8301126119f2576119f1611544565b5b8135611a0284826020860161199d565b91505092915050565b5f60208284031215611a2057611a1f6113a4565b5b5f82013567ffffffffffffffff811115611a3d57611a3c6113a8565b5b611a49848285016119de565b91505092915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680611a9657607f821691505b602082108103611aa957611aa8611a52565b5b50919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52603260045260245ffd5b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f60088302611b387fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82611afd565b611b428683611afd565b95508019841693508086168417925050509392505050565b5f819050919050565b5f611b7d611b78611b738461136a565b611b5a565b61136a565b9050919050565b5f819050919050565b611b9683611b63565b611baa611ba282611b84565b848454611b09565b825550505050565b5f90565b611bbe611bb2565b611bc9818484611b8d565b505050565b5b81811015611bec57611be15f82611bb6565b600181019050611bcf565b5050565b601f821115611c3157611c0281611adc565b611c0b84611aee565b81016020851015611c1a578190505b611c2e611c2685611aee565b830182611bce565b50505b505050565b5f82821c905092915050565b5f611c515f1984600802611c36565b1980831691505092915050565b5f611c698383611c42565b9150826002028217905092915050565b611c828261144b565b67ffffffffffffffff811115611c9b57611c9a6118e7565b5b611ca58254611a7f565b611cb0828285611bf0565b5f60209050601f831160018114611ce1575f8415611ccf578287015190505b611cd98582611c5e565b865550611d40565b601f198416611cef86611adc565b5f5b82811015611d1657848901518255600182019150602085019450602081019050611cf1565b86831015611d335784890151611d2f601f891682611c42565b8355505b6001600288020188555050505b505050505050565b5f604082019050611d5b5f830185611373565b8181036020830152611d6d818461149d565b90509392505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f611dad8261136a565b9150611db88361136a565b9250828203905081811115611dd057611dcf611d76565b5b92915050565b5f611de08261136a565b9150611deb8361136a565b9250828202611df98161136a565b91508282048414831517611e1057611e0f611d76565b5b5092915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601260045260245ffd5b5f611e4e8261136a565b9150611e598361136a565b925082611e6957611e68611e17565b5b828204905092915050565b5f611e7e8261136a565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203611eb057611eaf611d76565b5b600182019050919050565b5f611ec58261136a565b9150611ed08361136a565b9250828201905080821115611ee857611ee7611d76565b5b92915050565b5f611ef88261136a565b9150611f038361136a565b925082611f1357611f12611e17565b5b828206905092915050565b5f606082019050611f315f830186611373565b611f3e6020830185611373565b611f4b6040830184611373565b94935050505056fea2646970667358221220d45104fcfeba608c0ae696fef27e3bd86b1fa7f1eadbd51926bb80c63fe7667164736f6c63430008180033",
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
