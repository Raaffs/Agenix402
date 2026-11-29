package a2a

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"qore402/crypto/sign"
)

const microPerQOR int64 = 1_000_000

// Call 1 -> "1000000" uqor (1 QOR), Call 2 -> "2000000" uqor (2 QOR), etc.
func nextUQORAmount(callIndex int64) string {
	return strconv.FormatInt(callIndex*microPerQOR, 10)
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
}

func NewSessionClient(httpClient *http.Client, wallet *sign.AgentWallet, endpoint, payTo string) *SessionClient {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &SessionClient{
		HTTP:     httpClient,
		Wallet:   wallet,
		Endpoint: endpoint,
		PayTo:    payTo,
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

// SendCall executes one CNN request on the current session, bumping the QOR amount by +1 QOR
// each call while keeping the session's sequence frozen until session expiry or completion.
// Returns expired=true when the server responds with HTTP 410 Gone.
func (c *SessionClient) SendCall(ctx context.Context, input string) (expired bool, err error) {
	seq, err := c.ensureFrozenSequence(ctx)
	if err != nil {
		return false, err
	}

	nextCall := c.CallCount + 1
	amountUQOR := nextUQORAmount(nextCall)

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

	var signedTxB64 string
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
		if ch.PayTo != "" {
			recipient = ch.PayTo
		}
		sid := c.SessionID
		if sid == "" {
			sid = ch.SessionID
		}

		signedTxB64, err = c.Wallet.SignHybridTxBase64(recipient, amountUQOR, seq)
		if err != nil {
			return false, fmt.Errorf("sign hybrid tx: %w", err)
		}

		payload, err := json.Marshal(map[string]any{
			"sessionId":    sid,
			"callCount":    nextCall,
			"amount":       amountUQOR,
			"denom":        "uqor",
			"sequence":     seq,
			"clientPubKey": c.Wallet.Address(),
			"txRawB64":     signedTxB64,
		})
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

	if sid := resp.Header.Get("X-Session-ID"); sid != "" {
		c.SessionID = sid
	}
	c.CallCount = nextCall
	if signedTxB64 != "" {
		c.LastTxB64 = signedTxB64
	}
	return false, nil
}

// RunSession runs all inputs in a session, resetting and retrying once if the session expires (410).
func (c *SessionClient) RunSession(ctx context.Context, inputs []string) error {
	for _, in := range inputs {
		expired, err := c.SendCall(ctx, in)
		if err != nil {
			return err
		}
		if expired {
			c.ResetSession()
			expired, err = c.SendCall(ctx, in)
			if err != nil {
				return err
			}
			if expired {
				return fmt.Errorf("session expired immediately after reset")
			}
		}
		fmt.Printf("session=%s call=%d seq=%d amount=%s uqor\n",
			c.SessionID, c.CallCount, c.FrozenSeq, nextUQORAmount(c.CallCount))
	}
	return nil
}