package chain

import (
	"encoding/hex"
	"fmt"
	"qore402/common/connection"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/authenticator"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/messages"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/networks"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/tx"
)

func TestOpenEVMWindow(t *testing.T) {
	// ⚠️ Reminder: Never commit real mnemonics with mainnet funds to source control
	m := "obvious fatal bless orphan goddess lawn grape city bench glad feel heart client theme cannon royal hole claw include rule leaf melt ask pitch"
	net := networks.Networks["testnet"]

	acc, err := accounts.DeriveNativeAccount(m, 0)
	if err != nil {
		t.Fatalf("failed to derive native account: %v", err)
	}

	
	pqcKey, err := authenticator.DerivePQCCanonical(acc.Address, m)
	if err != nil {
		t.Fatalf("failed to derive pqc key pair: %v", err)
	}

	evm, _ := accounts.DeriveEVMAccount(m, 0)
	fmt.Println(evm.Address, hex.EncodeToString(evm.PrivateKey))

	// 1. Fetch live AccountNumber and Sequence from testnet REST
	accNum, seq, err := connection.GetAccountDetails(t.Context(), acc.Address, net.Endpoints.REST)
	if err != nil {
		t.Fatalf("failed to fetch account details: %v", err)
	}

	msg, err := messages.NewOpenEVMWindow(acc.Address, 100, 10, "100000")
	if err != nil {
		t.Fatalf("invalid open evm window params: %v", err)
	}

	// 2. Use BroadcastHybridAndWait so SignBytesVersion ("v2") is auto-resolved
	// and pass the Cosmos ChainID ("qorechain-diana"), AccountNumber, and Sequence
	out, err := tx.BroadcastHybridAndWait(tx.BroadcastHybridParams{
		Build: tx.BuildHybridMessagesParams{
			Account:       acc,
			PQCKeypair:    pqcKey,
			Messages:      []sdk.Msg{msg},
			AccountNumber: accNum,
			Sequence:      seq,
			Fee: tx.Fee{
				Amount: []tx.Coin{{Denom: "uqor", Amount: "100000"}},
				Gas:    "200000",
			},
			ChainID: net.ChainID, // "qorechain-diana" (NOT "9800")
		},
		RestURL: net.Endpoints.REST,
		Mode:    tx.BroadcastSync,
	})
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println(out.Result.Code, out.Result.Codespace, out.Result.TxHash)
}