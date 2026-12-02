package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
)

func TestAgentCardHandler(t *testing.T) {
	m,err:=accounts.GenerateMnemonic(128);
	if err!=nil{
		t.Fatal(err)
	}
	srv, err := NewSessionServer(payToAddress, "", "", 1_000_000, 5*time.Minute,m,0)
	if err != nil {
		t.Fatalf("NewSessionServer: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/.well-known/agent.json", nil)
	req.Host = "ai-node.test:4021"
	rec := httptest.NewRecorder()

	srv.HandleAgentCard(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var card AgentCard
	if err := json.Unmarshal(rec.Body.Bytes(), &card); err != nil {
		t.Fatalf("decode card: %v", err)
	}
	if card.URL != "http://ai-node.test:4021" {
		t.Fatalf("url = %q", card.URL)
	}
	if len(card.Skills) != 2 {
		t.Fatalf("skills = %d, want 2", len(card.Skills))
	}
}