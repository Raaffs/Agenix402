package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"qore402/internal/a2a"
	"qore402/chain"
	"qore402/crypto/sign"
)
type FindAuditorsArgs struct {
	RegistryAddress string  `json:"registry_address" jsonschema:"AuditorRegistry contract hex address"`
	StartBlock      uint64  `json:"start_block" jsonschema:"Start block for auditor event logs"`
	EndBlock        *uint64 `json:"end_block,omitempty" jsonschema:"Optional end block"`
}

type ForwardToAuditorArgs struct {
	AuditorURL string         `json:"auditor_url" jsonschema:"Auditor endpoint URL"`
	Account    string         `json:"account" jsonschema:"Account address being audited"`
	Reply      a2a.ServerReply `json:"reply" jsonschema:"ServerReply returned from the x402 session"`
}

type Dependencies struct {
	Wallet      *sign.AgentWallet
	Conn        *chain.QoreConn
	HTTPClient  *http.Client
}

type FindRegisteredAgentsArgs struct {
	RegistryAddress string  `json:"registry_address" jsonschema:"AgentRegistry contract hex address"`
	StartBlock      uint64  `json:"start_block" jsonschema:"Start block for AgentRegistered filter"`
	EndBlock        *uint64 `json:"end_block,omitempty" jsonschema:"Optional end block"`
	MaxRiskScore    int64   `json:"max_risk_score,omitempty" jsonschema:"Optional exclusive risk score ceiling (e.g. 40)"`
}

type FetchAgentCardsArgs struct {
	URIs []string `json:"uris" jsonschema:"Candidate agentCardURI values from registered agents"`
}

type AccountDetailsArgs struct {
	Address string `json:"address" jsonschema:"Account address on QoreChain"`
	RestURL string `json:"rest_url,omitempty" jsonschema:"Optional REST override (defaults to Conn config REST)"`
}

type AccountDetailsResult struct {
	AccountNumber uint64 `json:"account_number"`
	Sequence      uint64 `json:"sequence"`
}

type SignHybridTxArgs struct {
	To       string `json:"to" jsonschema:"Recipient address"`
	Amount   string `json:"amount" jsonschema:"Payment amount in base units"`
	Sequence uint64 `json:"sequence" jsonschema:"Account sequence nonce"`
}

type SignHybridTxResult struct {
	SignedPayload []byte `json:"signed_payload"`
}

type RunX402SessionArgs struct {
	Endpoint         string   `json:"endpoint" jsonschema:"Selected agent endpoint URL from /.well-known/agent.json"`
	PayTo            string   `json:"pay_to" jsonschema:"Recipient / payTo address"`
	TxID             string   `json:"tx_id,omitempty" jsonschema:"Optional session or payment tx ID"`
	BasePayPerCall   int64    `json:"base_pay_per_call" jsonschema:"Base payment amount per call"`
	Inputs           []string `json:"inputs" jsonschema:"Input payloads to send in the session"`
}

func toJSONResult(v any) (*mcp.CallToolResult, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}},
	}, nil
}

func New(deps Dependencies) *mcp.Server {
	httpClient := deps.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}

	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "qore402-mcp",
		Version: "0.3.0",
	}, nil)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "find_registered_agents",
		Description: "Queries AgentRegistered events and enriches each agent with its latest trust score.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args FindRegisteredAgentsArgs) (*mcp.CallToolResult, []chain.RegisteredAgent, error) {
		agents, err := deps.Conn.FindRegisteredAgents(ctx, common.HexToAddress(args.RegistryAddress), args.StartBlock, args.EndBlock)
		if err != nil {
			return nil, nil, err
		}
		if args.MaxRiskScore > 0 {
			limit := big.NewInt(args.MaxRiskScore)
			filtered := make([]chain.RegisteredAgent, 0, len(agents))
			for _, ag := range agents {
				if ag.Score != nil && ag.Score.Cmp(limit) < 0 {
					filtered = append(filtered, ag)
				}
			}
			agents = filtered
		}
		res, err := toJSONResult(agents)
		return res, agents, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "fetch_agent_cards",
		Description: "Fetches /.well-known/agent.json in parallel for candidate agentCardURIs with timeout handling.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args FetchAgentCardsArgs) (*mcp.CallToolResult, []a2a.AgentCardResult, error) {
		cards := a2a.FetchAgentCards(ctx, args.URIs)
		res, err := toJSONResult(cards)
		return res, cards, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "get_account_details",
		Description: "Fetches account_number and sequence for an account from QoreChain REST.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args AccountDetailsArgs) (*mcp.CallToolResult, AccountDetailsResult, error) {
		rest := args.RestURL
		if rest == "" {
			rest = deps.Conn.Config().REST
		}
		accNum, seq, err := chain.GetAccountDetails(ctx, args.Address, rest)
		if err != nil {
			return nil, AccountDetailsResult{}, err
		}
		out := AccountDetailsResult{AccountNumber: accNum, Sequence: seq}
		res, err := toJSONResult(out)
		return res, out, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "build_offline_hybrid_tx",
		Description: "Builds and signs a hybrid secp256k1 + ML-DSA-87 bank transfer offline.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, args SignHybridTxArgs) (*mcp.CallToolResult, SignHybridTxResult, error) {
		if deps.Wallet == nil {
			return nil, SignHybridTxResult{}, fmt.Errorf("agent wallet is nil")
		}
		raw, err := deps.Wallet.BuildOfflineHybridTx(args.To, args.Amount, args.Sequence)
		if err != nil {
			return nil, SignHybridTxResult{}, err
		}
		out := SignHybridTxResult{SignedPayload: raw}
		res, err := toJSONResult(out)
		return res, out, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "run_x402_session",
		Description: "Runs an x402 payment session against the chosen agent endpoint and returns ServerReply items.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args RunX402SessionArgs) (*mcp.CallToolResult, []a2a.ServerReply, error) {
		sess := a2a.NewSessionClient(httpClient, deps.Wallet, args.Endpoint, args.PayTo, args.TxID)
		replies, err := sess.RunSession(ctx, args.BasePayPerCall, args.Inputs)
		if err != nil {
			return nil, nil, err
		}
		res, err := toJSONResult(replies)
		return res, replies, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "find_registered_auditors",
		Description: "Queries registered auditors and their trust scores and base models from the auditor registry.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args FindAuditorsArgs) (*mcp.CallToolResult, []chain.RegisteredAuditor, error) {
		auditors, err := deps.Conn.FindRegisteredAuditors(ctx, common.HexToAddress(args.RegistryAddress), args.StartBlock, args.EndBlock)
		if err != nil {
			return nil, nil, err
		}
		res, err := toJSONResult(auditors)
		return res, auditors, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "forward_server_reply_to_auditor",
		Description: "Forwards an x402 ServerReply to an auditor endpoint to verify result given by agent. Auditor also verifies signatures and hashes.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args ForwardToAuditorArgs) (*mcp.CallToolResult, a2a.AuditResponse, error) {
		resp, err := a2a.ForwardServerReplyToAuditor(ctx, httpClient, args.AuditorURL, args.Account, args.Reply)
		if err != nil {
			return nil, a2a.AuditResponse{}, err
		}
		res, err := toJSONResult(resp)
		return res, resp, err
	})

	return srv
}