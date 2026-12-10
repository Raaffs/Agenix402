package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"qore402/common/crypto"
)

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
			"sessionId":      reqSessionID,
			"callCount":      nextCall,
			"amount":         wantAmount,
			"denom":          s.denom,
			"payTo":          s.payTo,
			"mlkemPublicKey": base64.StdEncoding.EncodeToString(s.kemKeys.MlkemPublicKey),
			"chainId":        s.chainID,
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

	isEncrypted := r.Header.Get(crypto.HeaderMLKEMEncrypted) == "true"

	rawJSON, err := base64.StdEncoding.DecodeString(sigHeader)
	if err != nil {
		http.Error(w, "invalid PAYMENT-SIGNATURE base64", http.StatusBadRequest)
		return
	}
	if isEncrypted {
		rawJSON, err = crypto.Decrypt(s.kemKeys, rawJSON, crypto.X402Purpose, s.chainID)
		if err != nil {
			http.Error(w, "decrypt PAYMENT-SIGNATURE failed", http.StatusBadRequest)
			return
		}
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
	if isEncrypted {
		encBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read encrypted body failed", http.StatusBadRequest)
			return
		}
		plainBody, err := crypto.Decrypt(s.kemKeys, encBody, crypto.X402Purpose, s.chainID)
		if err != nil {
			http.Error(w, "decrypt request body failed", http.StatusBadRequest)
			return
		}
		if err := json.Unmarshal(plainBody, &body); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
	} else {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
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
	if isEncrypted {
		if clientKEMB64 := r.Header.Get(crypto.HeaderMLKEMPublicKey); clientKEMB64 != "" {
			clientKEMPubKey, err := base64.StdEncoding.DecodeString(clientKEMB64)
			if err != nil {
				http.Error(w, "invalid "+crypto.HeaderMLKEMPublicKey, http.StatusBadRequest)
				return
			}
			respBytes, err := json.Marshal(signedResp)
			if err != nil {
				http.Error(w, "marshal response failed", http.StatusInternalServerError)
				return
			}
			encResp, err := crypto.Encrypt([][]byte{clientKEMPubKey}, respBytes, crypto.X402Purpose, s.chainID)
			if err != nil {
				http.Error(w, "encrypt response failed", http.StatusInternalServerError)
				return
			}
			w.Header().Set(crypto.HeaderMLKEMEncrypted, "true")
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(encResp)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(signedResp)
}

func (s *SessionServer) HandleCNN(w http.ResponseWriter, r *http.Request) {
	s.handleEndpoint(w, r, s.classifyCat)
}

func (s *SessionServer) HandleSketchyCNN(w http.ResponseWriter, r *http.Request) {
	s.handleEndpoint(w, r, s.sketchyCNN)
}
