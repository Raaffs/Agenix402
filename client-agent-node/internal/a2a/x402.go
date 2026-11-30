package a2a

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"qore402/crypto/sign"

	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)
type serverReply struct {
	SessionID    string `json:"sessionId"`
	TxID         string `json:"txId"`
	CallCount    int64  `json:"callCount"`
	Amount       string `json:"amount"`
	Denom        string `json:"denom"`
	Result       string `json:"result"`
	ServerPubKey string `json:"serverPubKey"`
	ServerSigHex string `json:"serverSigHex"`
}

// Call 1 -> 1 * baseAmount, Call 2 -> 2 * baseAmount, etc.
func nextUQORAmount(callIndex int64, baseAmount int64) string {
	return strconv.FormatInt(callIndex*baseAmount, 10)
}

type SessionClient struct {
	HTTP           *http.Client
	Wallet         *sign.AgentWallet
	Endpoint       string
	PayTo          string
	SessionID      string
	CallCount      int64
	FrozenSeq      uint64
	SeqInitialized bool
	LastTxB64      string
	TxID		   string
}

func NewSessionClient(httpClient *http.Client, wallet *sign.AgentWallet, endpoint, payTo string, txid string) *SessionClient {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &SessionClient{
		HTTP:     httpClient,
		Wallet:   wallet,
		Endpoint: endpoint,
		PayTo:    payTo,
		TxID: 	  txid,
	}
}

func (c *SessionClient) ResetSession() {
	c.SessionID = ""
	c.CallCount = 0
	c.FrozenSeq = 0
	c.SeqInitialized = false
	c.LastTxB64 = ""
}

func (c *SessionClient) ensureFrozenSequence(ctx context.Context) (uint64, error) {
	if c.SessionID == "" || !c.SeqInitialized {
		_, seqNo, err := sign.GetAccountDetails(ctx, c.Wallet.Address(), c.Wallet.REST)
		if err != nil {
			return 0, fmt.Errorf("fetch account sequence: %w", err)
		}
		c.FrozenSeq = seqNo
		c.SeqInitialized = true
	}
	return c.FrozenSeq, nil
}

// SendCall executes one CNN request on the current session, bumping the QOR amount each call
// while keeping the session's sequence frozen until session expiry or completion.
// Returns expired=true when the server responds with HTTP 410 Gone.
func (c *SessionClient) SendCall(ctx context.Context, input string, basePay int64) (expired bool, err error) {
	seq, err := c.ensureFrozenSequence(ctx)
	if err != nil {
		return false, err
	}

	nextCall := c.CallCount + 1
	amountUQOR := nextUQORAmount(nextCall, basePay)

	doReq := func(paymentHeader string) (*http.Response, error) {
		body, err := json.Marshal(map[string]string{"input": input})
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		if c.SessionID != "" {
			req.Header.Set("X-Session-ID", c.SessionID)
		}
		if paymentHeader != "" {
			req.Header.Set("PAYMENT-SIGNATURE", paymentHeader)
		}
		return c.HTTP.Do(req)
	}

	resp, err := doReq("")
	if err != nil {
		return false, err
	}

	if resp.StatusCode == http.StatusGone {
		_ = resp.Body.Close()
		return true, nil
	}

	if resp.StatusCode == http.StatusPaymentRequired {
		_ = resp.Body.Close()

		var ch struct {
			SessionID string `json:"sessionId"`
			PayTo     string `json:"payTo"`
		}

		if rawCh, err := base64.StdEncoding.DecodeString(resp.Header.Get("PAYMENT-REQUIRED")); err == nil {
			_ = json.Unmarshal(rawCh, &ch)
		}

		recipient := c.PayTo
		if recipient == "" {
			recipient = ch.PayTo
		}

		sid := c.SessionID
		if sid == "" {
			sid = ch.SessionID
		}


		receipt, err := c.Wallet.BuildOfflineHybridTx(recipient, amountUQOR, seq)
		if err != nil {
			return false, fmt.Errorf("sign hybrid tx: %w", err)
		}

		mldsaPubKey, ecdsaPubKey := c.Wallet.GetMLDSAAndECDSAPublicKey()

		payloadMap := map[string]any{
			"sessionId":      sid,
			"txId" 	   : 	 c.TxID,
			"callCount":      nextCall,
			"amount":         amountUQOR,
			"denom":          "uqor",
			"sequence":       seq,
			"hybridTx":       receipt,
			"MLDSPublicKey":  mldsaPubKey,
			"ECDSAPublicKey": ecdsaPubKey,
		}


		payload, err := json.Marshal(payloadMap)
		if err != nil {
			return false, err
		}

		resp, err = doReq(base64.StdEncoding.EncodeToString(payload))
		if err != nil {
			return false, err
		}
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusGone {
		return true, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}

	var out serverReply
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, fmt.Errorf("decode response: %w", err)
	}

	pubBytes, err := hex.DecodeString(out.ServerPubKey)
	if err != nil {
		return false, fmt.Errorf("decode server pubkey: %w", err)
	}
	sigBytes, err := hex.DecodeString(out.ServerSigHex)
	if err != nil {
		return false, fmt.Errorf("decode server sig: %w", err)
	}

	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s", out.SessionID, out.TxID, out.CallCount, out.Amount, out.Denom, out.Result))
	if !pqc.PQCVerify(pubBytes, msg, sigBytes) {
		return false, fmt.Errorf("invalid server PQC signature")
	}

	if sid := resp.Header.Get("X-Session-ID"); sid != "" {
		c.SessionID = sid
	}
	c.CallCount = nextCall
	return false, nil
}

// RunSession runs all inputs in a session, resetting and retrying once if the session expires (410).
func (c *SessionClient) RunSession(ctx context.Context, basePayPerCallAmount int64, inputs []string) error {
	for _, in := range inputs {
		expired, err := c.SendCall(ctx, in, basePayPerCallAmount)
		if err != nil {
			return err
		}
		if expired {
			c.ResetSession()
			expired, err = c.SendCall(ctx, in, basePayPerCallAmount)
			if err != nil {
				return err
			}
			if expired {
				return fmt.Errorf("session expired immediately after reset")
			}
		}
		fmt.Printf("session=%s call=%d seq=%d amount=%s uqor\n",
			c.SessionID, c.CallCount, c.FrozenSeq, nextUQORAmount(c.CallCount, basePayPerCallAmount))
	}
	return nil
}