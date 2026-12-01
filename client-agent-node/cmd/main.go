package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"qore402/chain"
	"qore402/mcpserver"
	"qore402/config"
	"qore402/crypto/sign"
)

func main() {
	ctx := context.Background()

	connInterface, err := chain.Dial(config.Config{
		Target:   envOr("QORE_TARGET", "testnet"),
		REST:     os.Getenv("QORE_REST"),
		RPC:      os.Getenv("QORE_RPC"),
		EVM:      os.Getenv("QORE_EVM"),
		EVMWS:    os.Getenv("QORE_EVMWS"),
		Mnemonic: os.Getenv("QORE_MNEMONIC"),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "dial chain: %v\n", err)
		os.Exit(1)
	}

	qoreConn, ok := connInterface.(*chain.QoreConn)
	if !ok {
		fmt.Fprintf(os.Stderr, "unexpected chain conn type %T\n", connInterface)
		os.Exit(1)
	}

	wallet, err := sign.NewAgentWallet(sign.Config{
		Mnemonic: os.Getenv("QORE_MNEMONIC"),
		ChainID:  connInterface.ChainID(),
		RestURL:  connInterface.Config().REST,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "init wallet: %v\n", err)
		os.Exit(1)
	}

	srv := mcpserver.New(mcpserver.Dependencies{
		Wallet:      wallet,
		Conn:        qoreConn,
		HTTPClient:  &http.Client{Timeout: 15 * time.Second},
	})

	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil {
		fmt.Fprintf(os.Stderr, "mcp server error: %v\n", err)
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}