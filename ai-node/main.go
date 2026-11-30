package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

const (
	defaultTTL     = 15 * time.Minute
	payToAddress   = "qor1recipientaddress..."
	paymentDenom   = "uqor"
	defaultHFModel = "microsoft/resnet-50"
)

func expectedAmount(callIndex, basePay int64) string {
	return strconv.FormatInt(callIndex*basePay, 10)
}

type PaymentHeaderPayload struct {
	SessionID      string `json:"sessionId"`
	TxID           string `json:"txId"`
	CallCount      int64  `json:"callCount"`
	Amount         string `json:"amount"`
	Denom          string `json:"denom"`
	Sequence       uint64 `json:"sequence"`
	HybridTx       any    `json:"hybridTx"`
	MLDSAPublicKey string `json:"MLDSPublicKey"`
	ECDSAPublicKey string `json:"ECDSAPublicKey"`
}

type SessionState struct {
	ID          string
	MLDSAPubKey string
	CallCount   int64
	LastTx      any
	ExpiresAt   time.Time
}

type SignedOutput struct {
	SessionID    string `json:"sessionId"`
	TxID         string `json:"txId"`
	CallCount    int64  `json:"callCount"`
	Amount       string `json:"amount"`
	Denom        string `json:"denom"`
	Result       string `json:"result"`
	ServerPubKey string `json:"serverPubKey"`
	ServerSigHex string `json:"serverSigHex"`
}

type SessionServer struct {
	mu       sync.RWMutex
	sessions map[string]*SessionState
	ttl      time.Duration
	payTo    string
	denom    string
	basePay  int64
	hfToken  string
	hfModel  string
	httpCli  *http.Client
	keypair  pqc.Keypair
}

func NewSessionServer(payTo, hfToken, hfModel string, basePay int64, ttl time.Duration) (*SessionServer, error) {
	if ttl <= 0 {
		ttl = defaultTTL
	}
	if basePay <= 0 {
		basePay = 1_000_000
	}
	if hfModel == "" {
		hfModel = defaultHFModel
	}

	kp, err := pqc.GeneratePQCKeypair()
	if err != nil {
		return nil, fmt.Errorf("init PQC keypair: %w", err)
	}

	return &SessionServer{
		sessions: make(map[string]*SessionState),
		ttl:      ttl,
		payTo:    payTo,
		denom:    paymentDenom,
		basePay:  basePay,
		hfToken:  hfToken,
		hfModel:  hfModel,
		httpCli:  &http.Client{Timeout: 30 * time.Second},
		keypair:  kp,
	}, nil
}

func (s *SessionServer) signOutput(sessionID, txid string, callCount int64, amount, denom, result string) (SignedOutput, error) {
	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s", sessionID, txid, callCount, amount, denom, result))
	sig, err := pqc.PQCSign(s.keypair.SecretKey, msg)
	if err != nil {
		return SignedOutput{}, err
	}

	return SignedOutput{
		SessionID:    sessionID,
		TxID:         txid,
		CallCount:    callCount,
		Amount:       amount,
		Denom:        denom,
		Result:       result,
		ServerPubKey: hex.EncodeToString(s.keypair.PublicKey),
		ServerSigHex: hex.EncodeToString(sig),
	}, nil
}

type hfClassificationItem struct {
	Label string  `json:"label"`
	Score float64 `json:"score"`
}

func decodeOrReadImage(raw string) ([]byte, error) {
	if decoded, err := base64.StdEncoding.DecodeString(raw); err == nil && len(decoded) > 0 {
		return decoded, nil
	}
	return os.ReadFile(raw)
}

func formatIsCat(preds []hfClassificationItem) string {
	if len(preds) == 0 {
		return "no (0.00)"
	}
	top := preds[0]
	lbl := strings.ToLower(top.Label)
	ans := "no"
	if strings.Contains(lbl, "cat") && !strings.Contains(lbl, "caterpillar") {
		ans = "yes"
	}
	return fmt.Sprintf("%s (%.2f)", ans, top.Score)
}

func (s *SessionServer) classifyCat(ctx context.Context, input string) (string, error) {
	imgBytes, err := decodeOrReadImage(input)
	if err != nil {
		return "", fmt.Errorf("load image: %w", err)
	}

	url := fmt.Sprintf("https://router.huggingface.co/hf-inference/models/%s", s.hfModel)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(imgBytes))
	if err != nil {
		return "", err
	}
	if s.hfToken != "" {
		req.Header.Set("Authorization", "Bearer "+s.hfToken)
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := s.httpCli.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("hf status %d: %s", resp.StatusCode, string(b))
	}

	var preds []hfClassificationItem
	if err := json.NewDecoder(resp.Body).Decode(&preds); err != nil {
		return "", err
	}
	return formatIsCat(preds), nil
}

func (s *SessionServer) sketchyCNN(ctx context.Context, input string) (string, error) {
	_ = ctx
	return fmt.Sprintf("sketchy(%s)", input), nil
}

func (s *SessionServer) handleEndpoint(w http.ResponseWriter, r *http.Request, infer func(context.Context, string) (string, error)) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	now := time.Now()
	reqSessionID := r.Header.Get("X-Session-ID")

	var (
		prevCount    int64
		boundPubKey  string
		sessionFound bool
	)

	if reqSessionID != "" {
		s.mu.Lock()
		sess, exists := s.sessions[reqSessionID]
		if !exists {
			s.mu.Unlock()
			http.Error(w, "session expired or unknown", http.StatusGone)
			return
		}
		if now.After(sess.ExpiresAt) {
			delete(s.sessions, reqSessionID)
			s.mu.Unlock()
			http.Error(w, "session expired", http.StatusGone)
			return
		}
		sessionFound = true
		prevCount = sess.CallCount
		boundPubKey = sess.MLDSAPubKey
		s.mu.Unlock()
	}

	nextCall := prevCount + 1
	wantAmount := expectedAmount(nextCall, s.basePay)

	sigHeader := r.Header.Get("PAYMENT-SIGNATURE")
	if sigHeader == "" {
		challenge, _ := json.Marshal(map[string]any{
			"sessionId": reqSessionID,
			"callCount": nextCall,
			"amount":    wantAmount,
			"denom":     s.denom,
			"payTo":     s.payTo,
		})
		w.Header().Set("PAYMENT-REQUIRED", base64.StdEncoding.EncodeToString(challenge))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error":     "payment required",
			"callCount": nextCall,
			"amount":    wantAmount,
			"denom":     s.denom,
		})
		return
	}

	rawJSON, err := base64.StdEncoding.DecodeString(sigHeader)
	if err != nil {
		http.Error(w, "invalid PAYMENT-SIGNATURE base64", http.StatusBadRequest)
		return
	}

	var pay PaymentHeaderPayload
	if err := json.Unmarshal(rawJSON, &pay); err != nil {
		http.Error(w, "invalid PAYMENT-SIGNATURE json", http.StatusBadRequest)
		return
	}

	if pay.CallCount != nextCall || pay.Amount != wantAmount {
		http.Error(w, "callCount or amount mismatch", http.StatusPaymentRequired)
		return
	}
	if pay.Denom != "" && pay.Denom != s.denom {
		http.Error(w, "unsupported denom", http.StatusPaymentRequired)
		return
	}
	if pay.MLDSAPublicKey == "" || pay.HybridTx == nil {
		http.Error(w, "missing MLDSPublicKey or hybridTx", http.StatusBadRequest)
		return
	}
	if boundPubKey != "" && pay.MLDSAPublicKey != boundPubKey {
		http.Error(w, "MLDSPublicKey mismatch for session", http.StatusUnauthorized)
		return
	}

	var body struct {
		Input string `json:"input"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	resultText, err := infer(r.Context(), body.Input)
	if err != nil {
		http.Error(w, "inference failed: "+err.Error(), http.StatusBadGateway)
		return
	}

	sessionID := reqSessionID
	if sessionID == "" {
		sessionID = fmt.Sprintf("sess_%d", now.UnixNano())
	}

	s.mu.Lock()
	sess, exists := s.sessions[sessionID]
	if sessionFound && (!exists || now.After(sess.ExpiresAt)) {
		delete(s.sessions, sessionID)
		s.mu.Unlock()
		http.Error(w, "session expired", http.StatusGone)
		return
	}
	if !exists {
		sess = &SessionState{
			ID:          sessionID,
			MLDSAPubKey: pay.MLDSAPublicKey,
		}
		s.sessions[sessionID] = sess
	}
	if sess.CallCount != prevCount {
		s.mu.Unlock()
		http.Error(w, "session callCount conflict", http.StatusConflict)
		return
	}

	sess.CallCount = nextCall
	sess.LastTx = pay.HybridTx
	sess.ExpiresAt = now.Add(s.ttl)
	s.mu.Unlock()

	signedResp, err := s.signOutput(sessionID, pay.TxID, nextCall, wantAmount, s.denom, resultText)
	if err != nil {
		http.Error(w, "sign response failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("X-Session-ID", sessionID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(signedResp)
}

func (s *SessionServer) HandleCNN(w http.ResponseWriter, r *http.Request) {
	s.handleEndpoint(w, r, s.classifyCat)
}

func (s *SessionServer) HandleSketchyCNN(w http.ResponseWriter, r *http.Request) {
	s.handleEndpoint(w, r, s.sketchyCNN)
}

func main() {
	srv, err := NewSessionServer(
		payToAddress,
		os.Getenv("HF_TOKEN"),
		os.Getenv("HF_MODEL"),
		1_000_000,
		defaultTTL,
	)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/cnn", srv.HandleCNN)
	mux.HandleFunc("/sketchycnn", srv.HandleSketchyCNN)

	log.Println("listening on :4021 (/cnn and /sketchycnn)")
	log.Fatal(http.ListenAndServe(":4021", mux))
}