package main

import (
	"bufio"
	"context"
	"encoding/json"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"

	"qore402/auditor-node/chain"
	"qore402/common/config"
	conn "qore402/common/connection"
	"github.com/ethereum/go-ethereum/common"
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
	Address      string `json:"address"`
}

// AuditRequest is the HTTP request body for POST /audit.
type AuditRequest struct {
	SignedOutput SignedOutput `json:"signedOutput"`
}

// AuditResultPayload is the parsed structure of SignedOutput.Result.
type AuditResultPayload struct {
	Confidence int64 `json:"confidence"`
	Bool       bool  `json:"bool"`
}

// AuditResponse is returned by POST /audit.
type AuditResponse struct {
	Verified bool   `json:"verified"`
	Audited  bool   `json:"audited,omitempty"`
	Score    int64  `json:"score"`
	TxHash   string `json:"txHash,omitempty"`
	Error    string `json:"error,omitempty"`
}

// AuditChain is the subset of the chain connection used by /audit.
type AuditChain interface {
	Audit(ctx context.Context, txChannelAddr common.Address, txID [32]byte, score *big.Int) (*chain.AuditResult, error)
	GetTxAudits(ctx context.Context, txChannelAddr common.Address, txID [32]byte) (*chain.TxAudits, error)
}

const confidenceTolerance int64 = 10

var devTxChannelAddr = common.HexToAddress("0x0000000000000000000000000000000000000002")

// AuditorServer holds the dependencies shared by the HTTP handlers.
type AuditorServer struct {
	auditChain    AuditChain
	txChannelAddr common.Address
}

// dummyEval returns the auditor's own dummy {confidence, bool} evaluation.
func dummyEval() AuditResultPayload {
	return AuditResultPayload{Confidence: 90, Bool: true}
}

func shouldAudit(expected, actual AuditResultPayload) bool {
	if expected.Bool != actual.Bool {
		return true
	}
	diff := expected.Confidence - actual.Confidence
	if diff < 0 {
		diff = -diff
	}
	return diff > confidenceTolerance
}

func parseTxID(raw string) ([32]byte, error) {
	var out [32]byte
	cleaned := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(raw), "0x"), "0X")
	b, err := hex.DecodeString(cleaned)
	if err != nil {
		return out, fmt.Errorf("invalid txid hex: %w", err)
	}
	if len(b) != 32 {
		return out, fmt.Errorf("txid must be 32 bytes, got %d", len(b))
	}
	copy(out[:], b)
	return out, nil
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

	so := req.SignedOutput
	pubBytes, err := hex.DecodeString(strings.TrimPrefix(so.ServerPubKey, "0x"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, AuditResponse{Error: fmt.Sprintf("invalid serverPubKey hex: %v", err)})
		return
	}

	sigBytes, err := hex.DecodeString(strings.TrimPrefix(so.ServerSigHex, "0x"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, AuditResponse{Error: fmt.Sprintf("invalid serverSigHex hex: %v", err)})
		return
	}

	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s",
		so.SessionID, so.TxID, so.CallCount, so.Amount, so.Denom, so.Result, so.Address))
	if !pqc.PQCVerify(pubBytes, msg, sigBytes) {
		writeJSON(w, http.StatusUnauthorized, AuditResponse{Error: "invalid server PQC signature"})
		return
	}

	var actual AuditResultPayload
	if err := json.Unmarshal([]byte(so.Result), &actual); err != nil {
		writeJSON(w, http.StatusBadRequest, AuditResponse{Error: fmt.Sprintf("invalid result payload: %v", err)})
		return
	}

	expected := dummyEval()
	resp := AuditResponse{
		Verified: true,
		Score:    expected.Confidence,
	}

	if shouldAudit(expected, actual) {
		if s.auditChain == nil {
			resp.Error = "cannot submit on-chain audit: chain connection unavailable"
			writeJSON(w, http.StatusServiceUnavailable, resp)
			return
		}
		txID, err := parseTxID(so.TxID)
		if err != nil {
			resp.Error = err.Error()
			writeJSON(w, http.StatusBadRequest, resp)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		res, err := s.auditChain.Audit(ctx, s.txChannelAddr, txID, big.NewInt(expected.Confidence))
		if err != nil {
			resp.Error = fmt.Sprintf("txChannel.audit failed: %v", err)
			writeJSON(w, http.StatusBadGateway, resp)
			return
		}
		resp.Audited = true
		resp.TxHash = res.TxHash.Hex()
	}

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

type auditorConfig struct {
	addr         string
	txChannelHex string
	mnemonic     string
	target       string
	index        uint32
}

func startAuditor(baseChainCfg config.Config, ac auditorConfig) error {
	chainCfg := baseChainCfg
	if ac.target != "" {
		chainCfg.Target = ac.target
	}
	if ac.mnemonic != "" {
		chainCfg.Mnemonic = ac.mnemonic
	}

	var auditChain AuditChain
	if c, err := conn.Dial(chainCfg); err != nil {
		log.Printf("[%s] warning: failed to dial QoreChain (%v)", ac.addr, err)
	} else if qc, ok := c.(*conn.QoreConn); ok {
		auditChain = &chain.ClientConn{QoreConn: qc}
	}

	txChannelAddr := devTxChannelAddr
	if addrHex := strings.TrimSpace(ac.txChannelHex); addrHex != "" {
		txChannelAddr = common.HexToAddress(addrHex)
	} else {
		log.Printf("[%s] warning: TX_CHANNEL_ADDR not set; using placeholder %s", ac.addr, txChannelAddr.Hex())
	}

	srv := &AuditorServer{
		auditChain:    auditChain,
		txChannelAddr: txChannelAddr,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/audit", srv.handleAudit)

	log.Printf("[%s] auditor-node listening on %s", ac.addr, ac.addr)
	if err := http.ListenAndServe(ac.addr, mux); err != nil {
		return fmt.Errorf("[%s] server error: %w", ac.addr, err)
	}
	return nil
}

func main() {
	_ = loadDotEnvIfExists(".env")

	baseChainCfg := config.Config{
		Target:   envOrDefault("QORE_TARGET", "localnet"),
		REST:     envOrDefault("QORE_REST_URL", "http://localhost:1317"),
		RPC:      envOrDefault("QORE_RPC_URL", "http://localhost:26657"),
		EVM:      envOrDefault("QORE_EVM_URL", "http://localhost:8545"),
		EVMWS:    envOrDefault("QORE_EVM_WS_URL", "ws://localhost:8546"),
		Mnemonic: strings.TrimSpace(os.Getenv("QORE_MNEMONIC")),
	}

	defaultMnemonic := baseChainCfg.Mnemonic
	defaultTxChannel := os.Getenv("TX_CHANNEL_ADDR")

	nodes := []auditorConfig{
		{
			addr:         ":8082",
			mnemonic:     envOrDefault("AUDITOR_1_MNEMONIC", defaultMnemonic),
			txChannelHex: envOrDefault("TX_CHANNEL_ADDR_1", defaultTxChannel),
		},
		{
			addr:         ":8083",
			mnemonic:     envOrDefault("AUDITOR_2_MNEMONIC", defaultMnemonic),
			txChannelHex: envOrDefault("TX_CHANNEL_ADDR_2", defaultTxChannel),
		},
		{
			addr:         ":8084",
			mnemonic:     envOrDefault("AUDITOR_3_MNEMONIC", defaultMnemonic),
			txChannelHex: envOrDefault("TX_CHANNEL_ADDR_3", defaultTxChannel),
		},
	}

	errCh := make(chan error, len(nodes))
	for _, nodeCfg := range nodes {
		go func(cfg auditorConfig) {
			errCh <- startAuditor(baseChainCfg, cfg)
		}(nodeCfg)
	}

	log.Fatal(<-errCh)
}

// loadDotEnvIfExists loads a simple KEY=VALUE .env file. Real environment
// variables take precedence over values in the file.
func loadDotEnvIfExists(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}
