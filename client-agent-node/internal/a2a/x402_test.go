package a2a

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"qore402/crypto/sign"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

const testMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"

func TestSessionClient_SketchyCNN(t *testing.T) {
	sdk.GetConfig().SetBech32PrefixForAccount("qor", "qorpub")

	restSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"account":{"account_number":"1","sequence":"0"}}`))
	}))
	defer restSrv.Close()

	wallet, err := sign.NewAgentWallet(sign.Config{
		Mnemonic: testMnemonic,
		ChainID:  "qorechain-1",
		RestURL:  restSrv.URL,
	})
	if err != nil {
		t.Fatalf("NewAgentWallet: %v", err)
	}

	client := NewSessionClient(nil, wallet, "http://localhost:4021/sketchycnn", wallet.Address(), "tx-client-001")
	if err := client.RunSession(context.Background(), 1_000_000, []string{"1", "2"}); err != nil {
		t.Fatalf("RunSession: %v", err)
	}
}
