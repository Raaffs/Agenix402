package main

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"auditornode/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

// SignedOutput matches the signed payload produced by ai-node.
type SignedOutput struct {
	SessionID    string `json:"sessionId"`
	TxID         string `json:"txid"`
	CallCount    int64  `json:"callCount"`
	Amount       string `json:"amount"`
	Denom        string `json:"denom"`
	Result       string `json:"result"`
	ServerPubKey string `json:"serverPubKey"`
	ServerSigHex string `json:"serverSigHex"`
}

// VerifyAndSlashRequest is the HTTP request body for POST /verify.
type VerifyAndSlashRequest struct {
	SignedOutput
	Auditors []string `json:"auditors,omitempty"`
	Scores   []string `json:"scores,omitempty"`
	Mode     uint8    `json:"mode,omitempty"`
}

// SlashScoreParams are the input parameters required for AuditorRegistry.slashscore.
type SlashScoreParams struct {
	TxID        string   `json:"txId"`
	AuditorList []string `json:"auditorList"`
	Scores      []string `json:"scores"`
	Mode        uint8    `json:"mode"`
}

// VerifyAndSlashResponse is returned by POST /verify.
type VerifyAndSlashResponse struct {
	Verified    bool             `json:"verified"`
	SlashParams SlashScoreParams `json:"slashParams"`
	TxHash      string           `json:"txHash,omitempty"`
	Error       string           `json:"error,omitempty"`
}

// ServerReply mirrors the signed reply returned by ai-node for one call.
type ServerReply struct {
	SessionID    string `json:"sessionId"`
	TxID         string `json:"txId"`
	CallCount    int64  `json:"callCount"`
	Amount       string `json:"amount"`
	Denom        string `json:"denom"`
	Result       string `json:"result"`
	ServerPubKey string `json:"serverPubKey"`
	ServerSigHex string `json:"serverSigHex"`
}

// AuditRequest is the HTTP request body for POST /audit.
type AuditRequest struct {
	Account string `json:"account"`
	ServerReply
}

// AuditResponse is returned by POST /audit.
type AuditResponse struct {
	Verified          bool   `json:"verified"`
	Score             int64  `json:"score,omitempty"`
	OnChainPubKeyHash string `json:"onChainPubKeyHash,omitempty"`
	OnChainSigHash    string `json:"onChainSigHash,omitempty"`
	RebuiltSigHash    string `json:"rebuiltSigHash,omitempty"`
	Error             string `json:"error,omitempty"`
}

// AuditChain is the subset of the chain connection used by /audit.
type AuditChain interface {
	GetAgentRegistration(ctx context.Context, registryAddr, agentAddr common.Address, startBlock uint64) (*chain.AgentRegistration, error)
	EVMChainID(ctx context.Context) (*big.Int, error)
}

// TODO: replace with deployed values.
var (
	devAgentRegistryAddr = common.HexToAddress("0x0000000000000000000000000000000000000001")
	devChainID           = big.NewInt(402)
)

// devSkipSigHashCheck is temporary: the current AgentRegistry stores
// keccak256(mldsaSignature), not the domain hash rebuilt by rebuildSigHash.
// TODO: set to false once AgentRegistry stores the domain hash.
var devSkipSigHashCheck = true

// AuditorServer holds the dependencies shared by the HTTP handlers.
type AuditorServer struct {
	conn                    *chain.QoreConn
	auditChain              AuditChain
	registryAddr            common.Address
	agentRegistryAddr       common.Address
	agentRegistryStartBlock uint64
	privateKey              *ecdsa.PrivateKey
	skipChainCheck          bool
}

func verifySignedOutput(out SignedOutput) error {
	pubBytes, err := hex.DecodeString(strings.TrimPrefix(out.ServerPubKey, "0x"))
	if err != nil {
		return fmt.Errorf("invalid serverPubKey hex: %w", err)
	}
	sigBytes, err := hex.DecodeString(strings.TrimPrefix(out.ServerSigHex, "0x"))
	if err != nil {
		return fmt.Errorf("invalid serverSigHex hex: %w", err)
	}

	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s",
		out.SessionID, out.TxID, out.CallCount, out.Amount, out.Denom, out.Result))

	if !pqc.PQCVerify(pubBytes, msg, sigBytes) {
		return fmt.Errorf("PQC signature verification failed")
	}
	return nil
}

func buildSlashParams(req VerifyAndSlashRequest) (SlashScoreParams, [32]byte, []common.Address, []*big.Int, error) {
	txIDHash := common.HexToHash(req.TxID)

	auditors := make([]common.Address, 0, len(req.Auditors))
	auditorHexes := make([]string, 0, len(req.Auditors))
	for _, a := range req.Auditors {
		addr := common.HexToAddress(a)
		auditors = append(auditors, addr)
		auditorHexes = append(auditorHexes, addr.Hex())
	}

	scores := make([]*big.Int, 0, len(req.Scores))
	scoreStrs := make([]string, 0, len(req.Scores))
	for _, s := range req.Scores {
		val, ok := new(big.Int).SetString(s, 10)
		if !ok {
			return SlashScoreParams{}, [32]byte{}, nil, nil, fmt.Errorf("invalid score %q", s)
		}
		scores = append(scores, val)
		scoreStrs = append(scoreStrs, val.String())
	}

	params := SlashScoreParams{
		TxID:        txIDHash.Hex(),
		AuditorList: auditorHexes,
		Scores:      scoreStrs,
		Mode:        req.Mode,
	}
	return params, txIDHash, auditors, scores, nil
}

func (s *AuditorServer) handleVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req VerifyAndSlashRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("invalid json: %v", err)})
		return
	}

	if err := verifySignedOutput(req.SignedOutput); err != nil {
		writeJSON(w, http.StatusUnauthorized, VerifyAndSlashResponse{
			Verified: false,
			Error:    err.Error(),
		})
		return
	}

	params, txID, auditors, scores, err := buildSlashParams(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, VerifyAndSlashResponse{
			Verified: true,
			Error:    err.Error(),
		})
		return
	}

	resp := VerifyAndSlashResponse{
		Verified:    true,
		SlashParams: params,
	}

	if s.conn != nil && s.privateKey != nil && s.registryAddr != (common.Address{}) && len(auditors) > 0 && len(auditors) == len(scores) {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		res, err := s.conn.SlashScore(ctx, s.registryAddr, s.privateKey, txID, auditors, scores, req.Mode)
		if err != nil {
			resp.Error = fmt.Sprintf("slashscore failed: %v", err)
			writeJSON(w, http.StatusBadGateway, resp)
			return
		}
		resp.TxHash = res.TxHash.Hex()
	}

	writeJSON(w, http.StatusOK, resp)
}

// rebuildSigHash mirrors keccak256(abi.encodePacked(contractAddr, accountAddr, chainID)).
func rebuildSigHash(contractAddr, account common.Address, chainID *big.Int) [32]byte {
	packed := make([]byte, 0, common.AddressLength*2+common.HashLength)
	packed = append(packed, contractAddr.Bytes()...)
	packed = append(packed, account.Bytes()...)
	packed = append(packed, common.LeftPadBytes(chainID.Bytes(), common.HashLength)...)
	return crypto.Keccak256Hash(packed)
}

// dummyScore is a placeholder for the real auditor scoring logic.
func dummyScore(result string) int64 {
	return int64(len(result))
}

func (s *AuditorServer) handleAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, AuditResponse{Error: "method not allowed"})
		return
	}

	var req AuditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, AuditResponse{Error: fmt.Sprintf("invalid json: %v", err)})
		return
	}

	if !common.IsHexAddress(req.Account) {
		writeJSON(w, http.StatusBadRequest, AuditResponse{Error: "invalid or missing account address"})
		return
	}
	account := common.HexToAddress(req.Account)

	pubBytes, err := hex.DecodeString(strings.TrimPrefix(req.ServerPubKey, "0x"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, AuditResponse{Error: fmt.Sprintf("invalid serverPubKey hex: %v", err)})
		return
	}

	var resp AuditResponse
	if !s.skipChainCheck {
		if s.auditChain == nil {
			writeJSON(w, http.StatusServiceUnavailable, AuditResponse{Error: "chain connection unavailable"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		reg, err := s.auditChain.GetAgentRegistration(ctx, s.agentRegistryAddr, account, s.agentRegistryStartBlock)
		if err != nil {
			status := http.StatusBadGateway
			if errors.Is(err, chain.ErrAgentNotRegistered) {
				status = http.StatusNotFound
			}
			writeJSON(w, status, AuditResponse{Error: err.Error()})
			return
		}

		chainID, err := s.auditChain.EVMChainID(ctx)
		if err != nil {
			log.Printf("warning: failed to fetch EVM chain id (%v); using dev chain id", err)
			chainID = devChainID
		}
		if chainID == nil {
			chainID = devChainID
		}

		rebuilt := rebuildSigHash(s.agentRegistryAddr, account, chainID)
		resp = AuditResponse{
			OnChainPubKeyHash: hex.EncodeToString(reg.MldsaPubKeyHash[:]),
			OnChainSigHash:    hex.EncodeToString(reg.MldsaSigHash[:]),
			RebuiltSigHash:    hex.EncodeToString(rebuilt[:]),
		}

		if !devSkipSigHashCheck && rebuilt != reg.MldsaSigHash {
			resp.Error = fmt.Sprintf("rebuilt sig hash %s does not match on-chain %s",
				resp.RebuiltSigHash, resp.OnChainSigHash)
			writeJSON(w, http.StatusUnauthorized, resp)
			return
		}

		pubHash := crypto.Keccak256Hash(pubBytes)
		if pubHash != reg.MldsaPubKeyHash {
			resp.Error = fmt.Sprintf("server pubkey hash %s does not match on-chain %s",
				hex.EncodeToString(pubHash[:]), resp.OnChainPubKeyHash)
			writeJSON(w, http.StatusUnauthorized, resp)
			return
		}
	}

	sigBytes, err := hex.DecodeString(strings.TrimPrefix(req.ServerSigHex, "0x"))
	if err != nil {
		resp.Error = fmt.Sprintf("invalid serverSigHex hex: %v", err)
		writeJSON(w, http.StatusBadRequest, resp)
		return
	}

	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s",
		req.SessionID, req.TxID, req.CallCount, req.Amount, req.Denom, req.Result))
	if !pqc.PQCVerify(pubBytes, msg, sigBytes) {
		resp.Error = "invalid server PQC signature"
		writeJSON(w, http.StatusUnauthorized, resp)
		return
	}

	resp.Verified = true
	resp.Score = dummyScore(req.Result)
	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	cfg := chain.Config{
		Target:   envOrDefault("QORE_TARGET", "localnet"),
		REST:     envOrDefault("QORE_REST_URL", "http://localhost:1317"),
		RPC:      envOrDefault("QORE_RPC_URL", "http://localhost:26657"),
		EVM:      envOrDefault("QORE_EVM_URL", "http://localhost:8545"),
		EVMWS:    envOrDefault("QORE_EVM_WS_URL", "ws://localhost:8546"),
		Mnemonic: strings.TrimSpace(os.Getenv("QORE_MNEMONIC")),
	}

	var qoreConn *chain.QoreConn
	if conn, err := chain.Dial(cfg); err != nil {
		log.Printf("warning: failed to dial QoreChain (%v); /verify will return slashParams without submitting on-chain", err)
	} else if qc, ok := conn.(*chain.QoreConn); ok {
		qoreConn = qc
	}

	var privKey *ecdsa.PrivateKey
	if rawKey := strings.TrimSpace(os.Getenv("AUDITOR_PRIVATE_KEY")); rawKey != "" {
		k, err := crypto.HexToECDSA(strings.TrimPrefix(rawKey, "0x"))
		if err != nil {
			log.Fatalf("invalid AUDITOR_PRIVATE_KEY: %v", err)
		}
		privKey = k
	}

	var registryAddr common.Address
	if addrHex := strings.TrimSpace(os.Getenv("AUDITOR_REGISTRY_ADDR")); addrHex != "" {
		registryAddr = common.HexToAddress(addrHex)
	}

	agentRegistryAddr := devAgentRegistryAddr
	if addrHex := strings.TrimSpace(os.Getenv("AGENT_REGISTRY_ADDR")); addrHex != "" {
		agentRegistryAddr = common.HexToAddress(addrHex)
	} else {
		log.Printf("warning: AGENT_REGISTRY_ADDR not set; using placeholder %s", agentRegistryAddr.Hex())
	}

	var agentRegistryStartBlock uint64
	if raw := strings.TrimSpace(os.Getenv("AGENT_REGISTRY_START_BLOCK")); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			log.Fatalf("invalid AGENT_REGISTRY_START_BLOCK: %v", err)
		}
		agentRegistryStartBlock = v
	}
	if devSkipSigHashCheck {
		log.Printf("warning: devSkipSigHashCheck is enabled; /audit will not compare the rebuilt sig hash")
	}

	var auditChain AuditChain
	if qoreConn != nil {
		auditChain = qoreConn
	}

	skipChainCheck := strings.EqualFold(envOrDefault("AUDITOR_SKIP_CHAIN", "false"), "true") ||
		envOrDefault("AUDITOR_SKIP_CHAIN", "") == "1"
	if skipChainCheck {
		log.Printf("warning: AUDITOR_SKIP_CHAIN is enabled; /audit will skip on-chain key retrieval")
	}

	srv := &AuditorServer{
		conn:                    qoreConn,
		auditChain:              auditChain,
		registryAddr:            registryAddr,
		agentRegistryAddr:       agentRegistryAddr,
		agentRegistryStartBlock: agentRegistryStartBlock,
		privateKey:              privKey,
		skipChainCheck:          skipChainCheck,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/verify", srv.handleVerify)
	mux.HandleFunc("/audit", srv.handleAudit)

	addr := envOrDefault("AUDITOR_LISTEN_ADDR", ":8082")
	log.Printf("auditor-node listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
