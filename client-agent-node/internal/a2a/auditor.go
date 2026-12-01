package a2a

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// AuditRequest is the request body sent to an auditor node's /audit endpoint.
// It embeds ServerReply so its fields are marshaled flat alongside account,
// matching the auditor-node contract.
type AuditRequest struct {
	Account string `json:"account"`
	ServerReply
}

// AuditResponse is the response returned by an auditor node's /audit endpoint.
type AuditResponse struct {
	Verified          bool   `json:"verified"`
	Score             int64  `json:"score,omitempty"`
	OnChainPubKeyHash string `json:"onChainPubKeyHash,omitempty"`
	OnChainSigHash    string `json:"onChainSigHash,omitempty"`
	RebuiltSigHash    string `json:"rebuiltSigHash,omitempty"`
	Error             string `json:"error,omitempty"`
}

// ForwardServerReplyToAuditor forwards one server reply and an account address
// to an auditor node's POST /audit endpoint.
func ForwardServerReplyToAuditor(ctx context.Context, httpClient *http.Client, auditorURL string, account string, reply ServerReply) (AuditResponse, error) {
	if httpClient == nil {
		httpClient = &http.Client{}
	}

	body, err := json.Marshal(AuditRequest{
		Account:     account,
		ServerReply: reply,
	})
	if err != nil {
		return AuditResponse{}, fmt.Errorf("marshal audit request: %w", err)
	}

	endpoint := strings.TrimRight(auditorURL, "/") + "/audit"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return AuditResponse{}, fmt.Errorf("build audit request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return AuditResponse{}, fmt.Errorf("send audit request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return AuditResponse{}, fmt.Errorf("read audit response: %w", err)
	}

	var out AuditResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return AuditResponse{}, fmt.Errorf("audit request failed with status %d: %s", resp.StatusCode, string(respBody))
		}
		return AuditResponse{}, fmt.Errorf("decode audit response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if out.Error != "" {
			return out, fmt.Errorf("audit request failed with status %d: %s", resp.StatusCode, out.Error)
		}
		return out, fmt.Errorf("audit request failed with status %d", resp.StatusCode)
	}

	return out, nil
}
