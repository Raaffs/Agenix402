package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"qore402/client-agent-node/chain"
	"qore402/client-agent-node/mcpserver"
	"qore402/common/config"
	"qore402/common/connection"
	"qore402/common/wallet"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()
	sdk.GetConfig().SetBech32PrefixForAccount("qor", "qorpub")
	sdk.GetConfig().SetBech32PrefixForValidator("qorvaloper", "qorvaloperpub")
	sdk.GetConfig().SetBech32PrefixForConsensusNode("qorvalcons", "qorvalconspub")

	cfg, err := config.Load(".env")
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	connInterface, err := connection.Dial(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dial chain: %v\n", err)
		os.Exit(1)
	}

	qoreConn, ok := connInterface.(*connection.QoreConn)
	if !ok {
		fmt.Fprintf(os.Stderr, "unexpected chain conn type %T\n", connInterface)
		os.Exit(1)
	}

	wallet, err := wallet.NewAgentWallet(wallet.Config{
		Mnemonic: cfg.Mnemonic,
		ChainID:  connInterface.ChainID(),
		RestURL:  connInterface.Config().REST,
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "init wallet: %v\n", err)
		os.Exit(1)
	}

	srv := mcpserver.New(mcpserver.Dependencies{
		Wallet:              wallet,
		Conn:                &chain.ConnClient{QoreConn:  qoreConn},
		HTTPClient:          &http.Client{Timeout: 15 * time.Second},
		AgentRegistryAddr:   cfg.AgentRegistryAddr,
		AuditorRegistryAddr: cfg.AuditorRegistryAddr,
		TxChannelAddr:       cfg.TxChannelAddr,
	})

	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil {
		fmt.Fprintf(os.Stderr, "mcp server error: %v\n", err)
		os.Exit(1)
	}
}
