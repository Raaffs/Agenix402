// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package auditor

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
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_txChannel\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"AlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"AuditorNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAuditData\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotTxChannel\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"}],\"name\":\"UnknownAuditMode\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"baseModel\",\"type\":\"string\"}],\"name\":\"AuditorRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldScore\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newScore\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"penalty\",\"type\":\"uint256\"}],\"name\":\"AuditorSlashed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"AuditorStatusUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newTxChannel\",\"type\":\"address\"}],\"name\":\"TxChannelUpdated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"BASE_SLASH\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DEFAULT_TRUST_SCORE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SLASH_PER_ROUND\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MODE_BINARY_CONFIDENCE\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MODE_PREDICTION\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PREDICTION_TOLERANCE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"auditors\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"trustScore\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"},{\"internalType\":\"string\",\"name\":\"baseModel\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"getLatestAuditorTrustScore\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"getTrustScore\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"}],\"name\":\"getTxSubmissions\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"score\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"confidence\",\"type\":\"uint256\"}],\"internalType\":\"structAuditorRegistry.AuditSubmission[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"}],\"name\":\"isActiveAuditor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_baseModel\",\"type\":\"string\"}],\"name\":\"registerAuditor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"auditor\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"setAuditorActive\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_txChannel\",\"type\":\"address\"}],\"name\":\"setTxChannel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"txId\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"auditorList\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"scores\",\"type\":\"uint256[]\"},{\"internalType\":\"uint8\",\"name\":\"mode\",\"type\":\"uint8\"}],\"name\":\"slashscore\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"txChannel\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x608060405234801562000010575f80fd5b506040516200219538038062002195833981810160405281019062000036919062000121565b335f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055505062000151565b5f80fd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f620000eb82620000c0565b9050919050565b620000fd81620000df565b811462000108575f80fd5b50565b5f815190506200011b81620000f2565b92915050565b5f60208284031215620001395762000138620000bc565b5b5f62000148848285016200010b565b91505092915050565b612036806200015f5f395ff3fe608060405234801561000f575f80fd5b5060043610610109575f3560e01c806386c67ccb116100a0578063aeed5c1f1161006f578063aeed5c1f146102a7578063b7419ee1146102c5578063e09b5adc146102f5578063e1bf754714610325578063f007a7ba1461034357610109565b806386c67ccb146102315780638da5cb5b1461024f57806399e91c6a1461026d5780639f02f8f41461028957610109565b806347f9aa9f116100dc57806347f9aa9f146101975780635e09eea1146101c957806375b83f2a146101f95780637fc809531461021557610109565b80630df4a6ed1461010d57806320c1e2051461012b57806334f9d3791461015b578063354f63f414610179575b5f80fd5b61011561035f565b60405161012291906113fe565b60405180910390f35b61014560048036038101906101409190611482565b610363565b60405161015291906114c5565b60405180910390f35b6101636103ab565b60405161017091906114c5565b60405180910390f35b6101816103b0565b60405161018e91906114c5565b60405180910390f35b6101b160048036038101906101ac9190611482565b6103b5565b6040516101c093929190611582565b60405180910390f35b6101e360048036038101906101de9190611482565b61046d565b6040516101f091906114c5565b60405180910390f35b610213600480360381019061020e9190611482565b6104b5565b005b61022f600480360381019061022a91906116d1565b6105bf565b005b6102396108d2565b60405161024691906113fe565b60405180910390f35b6102576108d7565b6040516102649190611783565b60405180910390f35b610287600480360381019061028291906117c6565b6108fa565b005b610291610a2c565b60405161029e91906114c5565b60405180910390f35b6102af610a31565b6040516102bc91906114c5565b60405180910390f35b6102df60048036038101906102da9190611482565b610a36565b6040516102ec9190611804565b60405180910390f35b61030f600480360381019061030a919061181d565b610a8b565b60405161031c9190611970565b60405180910390f35b61032d610b7a565b60405161033a9190611783565b60405180910390f35b61035d60048036038101906103589190611ab8565b610b9f565b005b5f81565b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f01549050919050565b600a81565b603281565b6002602052805f5260405f205f91509050805f015490806001015f9054906101000a900460ff16908060020180546103ec90611b2c565b80601f016020809104026020016040519081016040528092919081815260200182805461041890611b2c565b80156104635780601f1061043a57610100808354040283529160200191610463565b820191905f5260205f20905b81548152906001019060200180831161044657829003601f168201915b5050505050905083565b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f01549050919050565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610539576040517f30cd747100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508073ffffffffffffffffffffffffffffffffffffffff167f0291374cb91afcd157e43f016d59933f9aff6740878807003623a91e5f126ff260405160405180910390a250565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610645576040517f248da6d200000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f8585905090505f81148061065d5750838390508114155b15610694576040517f783b5a5000000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f60ff168260ff16141580156106b15750600160ff168260ff1614155b156106f357816040517f4712e4870000000000000000000000000000000000000000000000000000000081526004016106ea91906113fe565b60405180910390fd5b60035f8881526020019081526020015f205f61070f9190611365565b5f5b8181101561088b5760035f8981526020019081526020015f20604051806080016040528089898581811061074857610747611b5c565b5b905060200201602081019061075d9190611482565b73ffffffffffffffffffffffffffffffffffffffff16815260200187878581811061078b5761078a611b5c565b5b90506020020135815260200160328888868181106107ac576107ab611b5c565b5b905060200201351015151581526020018787858181106107cf576107ce611b5c565b5b90506020020135815250908060018154018082558091505060019003905f5260205f2090600402015f909190919091505f820151815f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550602082015181600101556040820151816002015f6101000a81548160ff021916908315150217905550606082015181600301555050808061088390611bb6565b915050610711565b50600281101561089b57506108ca565b5f60ff168260ff16036108ba576108b58787878787610c8f565b6108c8565b6108c78787878787610ddd565b5b505b505050505050565b600181565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461097e576040517f30cd747100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f60025f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20905081816001015f6101000a81548160ff0219169083151502179055508273ffffffffffffffffffffffffffffffffffffffff167ff8d5bebae2fcad80cb807994292a852e618522687b296b1324542bd793ff1dc783604051610a1f9190611804565b60405180910390a2505050565b600a81565b602381565b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f206001015f9054906101000a900460ff169050919050565b606060035f8381526020019081526020015f20805480602002602001604051908101604052809291908181526020015f905b82821015610b6f578382905f5260205f2090600402016040518060800160405290815f82015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200160018201548152602001600282015f9054906101000a900460ff1615151515815260200160038201548152505081526020019060010190610abd565b505050509050919050565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6040518060600160405280603281526020016001151581526020018281525060025f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f820151815f01556020820151816001015f6101000a81548160ff0219169083151502179055506040820151816002019081610c379190611d9a565b509050503373ffffffffffffffffffffffffffffffffffffffff167fbe2314ca7d7ab70ff53ebdbccb6467ee9b37b1ebf5ea600ed5f5608623244100603283604051610c84929190611e69565b60405180910390a250565b5f610c9a8383611032565b90505f8383905090505f5b81811015610dd3575f83868684818110610cc257610cc1611b5c565b5b9050602002013511610cf857858583818110610ce157610ce0611b5c565b5b9050602002013584610cf39190611e97565b610d1e565b83868684818110610d0c57610d0b611b5c565b5b90506020020135610d1d9190611e97565b5b9050600a8111610d2e5750610dc0565b5f600a82610d3c9190611e97565b90505f600a80610d4c9190611eca565b8283600a610d5a9190611eca565b610d649190611eca565b610d6e9190611f38565b90505f8103610d7c57600190505b6023811115610d8a57602390505b610dbc8b8b8b87818110610da157610da0611b5c565b5b9050602002016020810190610db69190611482565b8361129d565b5050505b8080610dcb90611bb6565b915050610ca5565b5050505050505050565b5f8282905090505f805b82811015610e32576032858583818110610e0457610e03611b5c565b5b9050602002013510610e1f578180610e1b90611bb6565b9250505b8080610e2a90611bb6565b915050610de7565b505f82600283610e429190611eca565b101590505f610e518686611032565b90505f5b84811015611026575f6032888884818110610e7357610e72611b5c565b5b90506020020135101590505f84151582151514610f22575f60328a8a86818110610ea057610e9f611b5c565b5b905060200201351015610ed857898985818110610ec057610ebf611b5c565b5b905060200201356064610ed39190611e97565b610ef3565b898985818110610eeb57610eea611b5c565b5b905060200201355b9050606481600a610f049190611eca565b610f0e9190611f38565b600a610f1a9190611f68565b915050610fc8565b5f848a8a86818110610f3757610f36611b5c565b5b9050602002013511610f6d57898985818110610f5657610f55611b5c565b5b9050602002013585610f689190611e97565b610f93565b848a8a86818110610f8157610f80611b5c565b5b90506020020135610f929190611e97565b5b90506019811115610fc6576032601982610fad9190611e97565b600a610fb99190611eca565b610fc39190611f38565b91505b505b6023811115610fd657602390505b5f811115611011576110108c8c8c86818110610ff557610ff4611b5c565b5b905060200201602081019061100a9190611482565b8361129d565b5b5050808061101e90611bb6565b915050610e55565b50505050505050505050565b5f808383905090505f8167ffffffffffffffff81111561105557611054611994565b5b6040519080825280602002602001820160405280156110835781602001602082028036833780820191505090505b5090505f5b828110156110dc578585828181106110a3576110a2611b5c565b5b905060200201358282815181106110bd576110bc611b5c565b5b60200260200101818152505080806110d490611bb6565b915050611088565b505f5b828110156111dd575f6001826110f59190611f68565b90505b838110156111c95782828151811061111357611112611b5c565b5b602002602001015183828151811061112e5761112d611b5c565b5b602002602001015110156111b6575f8383815181106111505761114f611b5c565b5b6020026020010151905083828151811061116d5761116c611b5c565b5b602002602001015184848151811061118857611187611b5c565b5b602002602001018181525050808483815181106111a8576111a7611b5c565b5b602002602001018181525050505b80806111c190611bb6565b9150506110f8565b5080806111d590611bb6565b9150506110df565b5060016002836111ed9190611f9b565b0361122257806002836112009190611f38565b8151811061121157611210611b5c565b5b602002602001015192505050611297565b6002816002846112329190611f38565b8151811061124357611242611b5c565b5b602002602001015182600160028661125b9190611f38565b6112659190611e97565b8151811061127657611275611b5c565b5b60200260200101516112889190611f68565b6112929190611f38565b925050505b92915050565b5f60025f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2090505f815f015490505f818410156112fe5783826112f99190611e97565b611300565b5f5b905080835f01819055508473ffffffffffffffffffffffffffffffffffffffff16867fb6acb6e4be6bf141a0c593b98c7f1eb3937938da6b83b4b6c6d9be410870b70484848860405161135593929190611fcb565b60405180910390a3505050505050565b5080545f8255600402905f5260205f20908101906113839190611386565b50565b5b808211156113df575f8082015f6101000a81549073ffffffffffffffffffffffffffffffffffffffff0219169055600182015f9055600282015f6101000a81549060ff0219169055600382015f905550600401611387565b5090565b5f60ff82169050919050565b6113f8816113e3565b82525050565b5f6020820190506114115f8301846113ef565b92915050565b5f604051905090565b5f80fd5b5f80fd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f61145182611428565b9050919050565b61146181611447565b811461146b575f80fd5b50565b5f8135905061147c81611458565b92915050565b5f6020828403121561149757611496611420565b5b5f6114a48482850161146e565b91505092915050565b5f819050919050565b6114bf816114ad565b82525050565b5f6020820190506114d85f8301846114b6565b92915050565b5f8115159050919050565b6114f2816114de565b82525050565b5f81519050919050565b5f82825260208201905092915050565b5f5b8381101561152f578082015181840152602081019050611514565b5f8484015250505050565b5f601f19601f8301169050919050565b5f611554826114f8565b61155e8185611502565b935061156e818560208601611512565b6115778161153a565b840191505092915050565b5f6060820190506115955f8301866114b6565b6115a260208301856114e9565b81810360408301526115b4818461154a565b9050949350505050565b5f819050919050565b6115d0816115be565b81146115da575f80fd5b50565b5f813590506115eb816115c7565b92915050565b5f80fd5b5f80fd5b5f80fd5b5f8083601f840112611612576116116115f1565b5b8235905067ffffffffffffffff81111561162f5761162e6115f5565b5b60208301915083602082028301111561164b5761164a6115f9565b5b9250929050565b5f8083601f840112611667576116666115f1565b5b8235905067ffffffffffffffff811115611684576116836115f5565b5b6020830191508360208202830111156116a05761169f6115f9565b5b9250929050565b6116b0816113e3565b81146116ba575f80fd5b50565b5f813590506116cb816116a7565b92915050565b5f805f805f80608087890312156116eb576116ea611420565b5b5f6116f889828a016115dd565b965050602087013567ffffffffffffffff81111561171957611718611424565b5b61172589828a016115fd565b9550955050604087013567ffffffffffffffff81111561174857611747611424565b5b61175489828a01611652565b9350935050606061176789828a016116bd565b9150509295509295509295565b61177d81611447565b82525050565b5f6020820190506117965f830184611774565b92915050565b6117a5816114de565b81146117af575f80fd5b50565b5f813590506117c08161179c565b92915050565b5f80604083850312156117dc576117db611420565b5b5f6117e98582860161146e565b92505060206117fa858286016117b2565b9150509250929050565b5f6020820190506118175f8301846114e9565b92915050565b5f6020828403121561183257611831611420565b5b5f61183f848285016115dd565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b61187a81611447565b82525050565b611889816114ad565b82525050565b611898816114de565b82525050565b608082015f8201516118b25f850182611871565b5060208201516118c56020850182611880565b5060408201516118d8604085018261188f565b5060608201516118eb6060850182611880565b50505050565b5f6118fc838361189e565b60808301905092915050565b5f602082019050919050565b5f61191e82611848565b6119288185611852565b935061193383611862565b805f5b8381101561196357815161194a88826118f1565b975061195583611908565b925050600181019050611936565b5085935050505092915050565b5f6020820190508181035f8301526119888184611914565b905092915050565b5f80fd5b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6119ca8261153a565b810181811067ffffffffffffffff821117156119e9576119e8611994565b5b80604052505050565b5f6119fb611417565b9050611a0782826119c1565b919050565b5f67ffffffffffffffff821115611a2657611a25611994565b5b611a2f8261153a565b9050602081019050919050565b828183375f83830152505050565b5f611a5c611a5784611a0c565b6119f2565b905082815260208101848484011115611a7857611a77611990565b5b611a83848285611a3c565b509392505050565b5f82601f830112611a9f57611a9e6115f1565b5b8135611aaf848260208601611a4a565b91505092915050565b5f60208284031215611acd57611acc611420565b5b5f82013567ffffffffffffffff811115611aea57611ae9611424565b5b611af684828501611a8b565b91505092915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680611b4357607f821691505b602082108103611b5657611b55611aff565b5b50919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52603260045260245ffd5b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f611bc0826114ad565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203611bf257611bf1611b89565b5b600182019050919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f60088302611c597fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82611c1e565b611c638683611c1e565b95508019841693508086168417925050509392505050565b5f819050919050565b5f611c9e611c99611c94846114ad565b611c7b565b6114ad565b9050919050565b5f819050919050565b611cb783611c84565b611ccb611cc382611ca5565b848454611c2a565b825550505050565b5f90565b611cdf611cd3565b611cea818484611cae565b505050565b5b81811015611d0d57611d025f82611cd7565b600181019050611cf0565b5050565b601f821115611d5257611d2381611bfd565b611d2c84611c0f565b81016020851015611d3b578190505b611d4f611d4785611c0f565b830182611cef565b50505b505050565b5f82821c905092915050565b5f611d725f1984600802611d57565b1980831691505092915050565b5f611d8a8383611d63565b9150826002028217905092915050565b611da3826114f8565b67ffffffffffffffff811115611dbc57611dbb611994565b5b611dc68254611b2c565b611dd1828285611d11565b5f60209050601f831160018114611e02575f8415611df0578287015190505b611dfa8582611d7f565b865550611e61565b601f198416611e1086611bfd565b5f5b82811015611e3757848901518255600182019150602085019450602081019050611e12565b86831015611e545784890151611e50601f891682611d63565b8355505b6001600288020188555050505b505050505050565b5f604082019050611e7c5f8301856114b6565b8181036020830152611e8e818461154a565b90509392505050565b5f611ea1826114ad565b9150611eac836114ad565b9250828203905081811115611ec457611ec3611b89565b5b92915050565b5f611ed4826114ad565b9150611edf836114ad565b9250828202611eed816114ad565b91508282048414831517611f0457611f03611b89565b5b5092915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601260045260245ffd5b5f611f42826114ad565b9150611f4d836114ad565b925082611f5d57611f5c611f0b565b5b828204905092915050565b5f611f72826114ad565b9150611f7d836114ad565b9250828201905080821115611f9557611f94611b89565b5b92915050565b5f611fa5826114ad565b9150611fb0836114ad565b925082611fc057611fbf611f0b565b5b828206905092915050565b5f606082019050611fde5f8301866114b6565b611feb60208301856114b6565b611ff860408301846114b6565b94935050505056fea2646970667358221220157145375a7edf9937304f11dafe4268116190da25144768ed7eaad122aefab564736f6c63430008140033",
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

// GetLatestAuditorTrustScore is a free data retrieval call binding the contract method 0x20c1e205.
//
// Solidity: function getLatestAuditorTrustScore(address auditor) view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCaller) GetLatestAuditorTrustScore(opts *bind.CallOpts, auditor common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AuditorRegistry.contract.Call(opts, &out, "getLatestAuditorTrustScore", auditor)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLatestAuditorTrustScore is a free data retrieval call binding the contract method 0x20c1e205.
//
// Solidity: function getLatestAuditorTrustScore(address auditor) view returns(uint256)
func (_AuditorRegistry *AuditorRegistrySession) GetLatestAuditorTrustScore(auditor common.Address) (*big.Int, error) {
	return _AuditorRegistry.Contract.GetLatestAuditorTrustScore(&_AuditorRegistry.CallOpts, auditor)
}

// GetLatestAuditorTrustScore is a free data retrieval call binding the contract method 0x20c1e205.
//
// Solidity: function getLatestAuditorTrustScore(address auditor) view returns(uint256)
func (_AuditorRegistry *AuditorRegistryCallerSession) GetLatestAuditorTrustScore(auditor common.Address) (*big.Int, error) {
	return _AuditorRegistry.Contract.GetLatestAuditorTrustScore(&_AuditorRegistry.CallOpts, auditor)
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
