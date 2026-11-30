package chain

import (
	"fmt"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/authenticator"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/messages"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/tx"
)

func TestOpenEVMWindow(t *testing.T) {
	m, _ := accounts.GenerateMnemonic(256)
	acc, err := accounts.DeriveNativeAccount(m, 0)
	if err != nil {
		t.Fatalf("failed to derive native account %v", err)
	}
	pqcKey, err := authenticator.DerivePQCCanonical(acc.Address, m)
	if err != nil {
		t.Fatalf("failed to derive pqc key pair %v", err)
	}

	sender := acc.Address
	var blocks uint64 = 10
	var maxTxs uint64 = 5
	maxValueUQOR := "1000"

	msg, err := messages.NewOpenEVMWindow(sender, blocks, maxTxs, maxValueUQOR)
	if err != nil {
		t.Fatalf("invalid open evm window params: %v", err)
	}

	receipt, err := tx.BuildHybridMessages(tx.BuildHybridMessagesParams{
		Account:    acc,
		PQCKeypair: pqcKey,
		Messages:   []sdk.Msg{msg},
		Fee: tx.Fee{
			Amount: []tx.Coin{{Denom: "uqor", Amount: "5000"}},
			Gas:    "200000",
		},
		ChainID:       "9800",
		AccountNumber: 1,
		Sequence:      0,
	})
	if err != nil {
		t.Fatalf("failed to build hybrid messages: %v", err)
	}
	verified := pqc.PQCVerify(pqcKey.PublicKey, receipt.PQCSignedMessage, receipt.PQCSignature)
	if !verified {
		t.Fatal("PQCVerify returned false")
	}else{
		fmt.Println("pqc passed : ",verified)
	}
}