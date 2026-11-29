package chain

import "context"

type AgentCard struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Skills      []string `json:"skills,omitempty"`
}

func(q *qoreConn) findAgent(ctx context.Context, query string) ([]AgentCard, error) {
	_ = ctx
	_ = query
	return []AgentCard{
		{
			ID:          "agent-1",
			Name:        "Sample Paid Agent",
			URL:         "http://localhost:8080/invoke",
			Description: "A2A agent endpoint requiring x402 payment per minute.",
			Skills:      []string{"compute", "analysis"},
		},
	}, nil
}
