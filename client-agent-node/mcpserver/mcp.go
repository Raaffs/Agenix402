package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"qore402/client-agent-node/chain"
	"qore402/client-agent-node/internal/a2a"
	"qore402/common/connection"
	"qore402/common/wallet"

	"github.com/ethereum/go-ethereum/common"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FindAuditorsArgs struct {
	RegistryAddress string  `json:"registry_address,omitempty" jsonschema:"AuditorRegistry contract hex address (defaults to AUDITOR_REGISTRY_ADDR env)"`
	StartBlock      uint64  `json:"start_block" jsonschema:"Start block for auditor event logs"`
	EndBlock        *uint64 `json:"end_block,omitempty" jsonschema:"Optional end block"`
}

type ForwardToAuditorArgs struct {
	AuditorURLs []string        `json:"auditor_urls" jsonschema:"Auditor endpoint URLs (3-4 recommended)"`
	Account     string          `json:"account" jsonschema:"Account address being audited"`
	Reply       a2a.ServerReply `json:"reply" jsonschema:"ServerReply returned from the x402 session"`
}

type Dependencies struct {
	Wallet              *wallet.AgentWallet
	Conn                *chain.ConnClient
	HTTPClient          *http.Client
	AgentRegistryAddr   string
	AuditorRegistryAddr string
	TxChannelAddr       string
}

type FindRegisteredAgentsArgs struct {
	RegistryAddress string  `json:"registry_address,omitempty" jsonschema:"AgentRegistry contract hex address (defaults to AGENT_REGISTRY_ADDR env)"`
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

type MLKemRegistrationStatusArgs struct{
	Address string `json:""address"`
}

type MLKemRegistrationResult struct{
	Found bool `json:"found" jsonschema:"indicates if public key for address exist"`
	PublicKey []byte `json:"publicKey"`
}

type SignHybridTxResult struct {
	SignedPayload []byte `json:"signed_payload"`
}

// MCP structuredContent must be a JSON object, so list results are wrapped.
type AgentCardsResult struct {
	Cards []a2a.AgentCardResult `json:"cards"`
}

type RegisteredAgentsResult struct {
	Agents []chain.RegisteredAgent `json:"agents"`
}

type RegisteredAuditorsResult struct {
	Auditors []chain.RegisteredAuditor `json:"auditors"`
}

type X402SessionResult struct {
	Replies []a2a.ServerReply `json:"replies"`
}

type RunX402SessionArgs struct {
	Endpoint       string   `json:"endpoint" jsonschema:"Selected agent endpoint URL from /.well-known/agent.json"`
	PayTo          string   `json:"pay_to" jsonschema:"Recipient / payTo address"`
	TxID           string   `json:"tx_id,omitempty" jsonschema:"Optional session or payment tx ID"`
	BasePayPerCall int64    `json:"base_pay_per_call" jsonschema:"Base payment amount per call"`
	Inputs         []string `json:"inputs" jsonschema:"Input payloads to send in the session"`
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
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args FindRegisteredAgentsArgs) (*mcp.CallToolResult, RegisteredAgentsResult, error) {
		registry := args.RegistryAddress
		if registry == "" {
			registry = deps.AgentRegistryAddr
		}
		if registry == "" {
			return nil, RegisteredAgentsResult{}, fmt.Errorf("registry_address is required (set AGENT_REGISTRY_ADDR)")
		}
		agents, err := deps.Conn.FindRegisteredAgents(ctx, common.HexToAddress(registry), args.StartBlock, args.EndBlock)
		if err != nil {
			return nil, RegisteredAgentsResult{}, err
		}
		
		out := RegisteredAgentsResult{Agents: agents}
		res, err := toJSONResult(out)
		return res, out, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "fetch_agent_cards",
		Description: "Fetches /.well-known/agent.json in parallel for candidate agentCardURIs with timeout handling.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args FetchAgentCardsArgs) (*mcp.CallToolResult, AgentCardsResult, error) {
		out := AgentCardsResult{Cards: a2a.FetchAgentCards(ctx, args.URIs)}
		res, err := toJSONResult(out)
		return res, out, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "get_account_details",
		Description: "Fetches account_number and sequence for an account from QoreChain REST.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args AccountDetailsArgs) (*mcp.CallToolResult, AccountDetailsResult, error) {
		rest := args.RestURL
		if rest == "" {
			rest = deps.Conn.Config().REST
		}
		accNum, seq, err := connection.GetAccountDetails(ctx, args.Address, rest)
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

	mcp.AddTool(srv,&mcp.Tool{
		Name: "check_register_ml_kem_key_info",
		Description: "checks and returns registration info of ml kem key on chain",
	},func(_ context.Context, _ *mcp.CallToolRequest, args MLKemRegistrationStatusArgs) (*mcp.CallToolResult, MLKemRegistrationResult , error) {
		if deps.Wallet==nil{
			return nil, MLKemRegistrationResult{Found: false}, fmt.Errorf("agent wallet is nil")
		}
		keyInfo,err:=deps.Conn.MLKEMRegistrationInfo(args.Address);if err!=nil{
			return nil, MLKemRegistrationResult{Found: false}, fmt.Errorf("agent wallet is nil")
		}
		if !keyInfo.Found{
			return nil, MLKemRegistrationResult{Found: false}, fmt.Errorf("agent wallet is nil")
		}
		res,err:=toJSONResult(keyInfo);if err!=nil{
			return nil, MLKemRegistrationResult{Found: false}, fmt.Errorf("agent wallet is nil")
		}
		out:=MLKemRegistrationResult{
			Found: keyInfo.Found,
			PublicKey: keyInfo.Key.PublicKey,
		}
		return res,out,nil
	})

	mcp.AddTool(srv,&mcp.Tool{
		Name: "register_ml_kem_key",
		Description: "Registers an ML KEM key on chain",
		//input arg isn't required for this
	},func(_ context.Context, _ *mcp.CallToolRequest,_ struct{}) (*mcp.CallToolResult,any,error) {
		if deps.Wallet==nil{
			return nil,"",fmt.Errorf("agent wallet is nil")
		}
		if err:=deps.Wallet.RegisterMLKEM();err!=nil{
			return nil,"",fmt.Errorf("failed to register ml_kem_key %w",err)
		}
		res,err:=toJSONResult(struct{Result string `json:"result"`}{"ml kem key registered successfully"});if err!=nil{
			return nil,"",fmt.Errorf("failed to register ml_kem_key %w",err)
		}
		return res,struct{string `json:"result"`}{"ml kem key registered successfully"},nil
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "run_x402_session",
		Description: "Runs an x402 payment session against the chosen agent endpoint and returns ServerReply items.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args RunX402SessionArgs) (*mcp.CallToolResult, X402SessionResult, error) {
		sess := a2a.NewSessionClient(httpClient, deps.Wallet, args.Endpoint, args.PayTo, args.TxID)
		replies, err := sess.RunSession(ctx, args.BasePayPerCall, args.Inputs)
		if err != nil {
			return nil, X402SessionResult{}, err
		}
		out := X402SessionResult{Replies: replies}
		res, err := toJSONResult(out)
		return res, out, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "find_registered_auditors",
		Description: "Queries registered auditors and their trust scores and base models from the auditor registry.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args FindAuditorsArgs) (*mcp.CallToolResult, RegisteredAuditorsResult, error) {
		registry := args.RegistryAddress
		if registry == "" {
			registry = deps.AuditorRegistryAddr
		}
		if registry == "" {
			return nil, RegisteredAuditorsResult{}, fmt.Errorf("registry_address is required (set AUDITOR_REGISTRY_ADDR)")
		}
		auditors, err := deps.Conn.FindRegisteredAuditors(ctx, common.HexToAddress(registry), args.StartBlock, args.EndBlock)
		if err != nil {
			return nil, RegisteredAuditorsResult{}, err
		}
		out := RegisteredAuditorsResult{Auditors: auditors}
		res, err := toJSONResult(out)
		return res, out, err
	})

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "forward_server_reply_to_auditor",
		Description: "Forwards an x402 ServerReply to multiple auditor endpoints concurrently and aggregates their verification verdicts and scores.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args ForwardToAuditorArgs) (*mcp.CallToolResult, a2a.AuditResponse, error) {
		if len(args.AuditorURLs) == 0 {
			return nil, a2a.AuditResponse{}, fmt.Errorf("no auditor urls provided")
		}
		responses, err := a2a.ForwardServerReplyToAuditors(ctx, httpClient, args.AuditorURLs, args.Account, args.Reply)
		if err != nil {
			return nil, a2a.AuditResponse{}, err
		}
		resp := a2a.AggregateAuditResponses(responses)
		res, err := toJSONResult(resp)
		return res, resp, err
	})

	return srv
}
