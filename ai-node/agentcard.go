package main

import (
	"encoding/json"
	"net/http"
)

// A2A discovery card (v0.3).
// Spec: https://a2a-protocol.org/v0.3.0/specification/#55-agentcard-object-structure
type AgentCard struct {
	ProtocolVersion    string       `json:"protocolVersion"`
	Name               string       `json:"name"`
	Description        string       `json:"description"`
	URL                string       `json:"url"`
	PreferredTransport string       `json:"preferredTransport"`
	Version            string       `json:"version"`
	Capabilities       Capabilities `json:"capabilities"`
	DefaultInputModes  []string     `json:"defaultInputModes"`
	DefaultOutputModes []string     `json:"defaultOutputModes"`
	Skills             []AgentSkill `json:"skills"`
}

type Capabilities struct {
	Streaming         bool `json:"streaming"`
	PushNotifications bool `json:"pushNotifications"`
}

type AgentSkill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Url         string   `json:"url"`
}

// HandleAgentCard serves the agent card at /.well-known/agent.json.
func (s *SessionServer) HandleAgentCard(w http.ResponseWriter, r *http.Request) {
	card := AgentCard{
		ProtocolVersion:    "0.3.0",
		Name:               "Qore402 AI Node",
		Description:        "Pay-per-call image classification node.",
		URL:                "http://" + r.Host,
		PreferredTransport: "HTTP+JSON",
		Version:            "1.0.0",
		DefaultInputModes:  []string{"application/json"},
		DefaultOutputModes: []string{"application/json"},
		Skills: []AgentSkill{
			{
				ID:          "cnn",
				Name:        "Cat Image Classifier",
				Description: "Reports whether an image contains a cat. POST /cnn",
				Tags:        []string{"image", "classification"},
				Url:         "http://" + r.Host + "/cnn",
			},
			{
				ID:          "sketchycnn",
				Name:        "Sketchy CNN",
				Description: "Placeholder classifier for testing. POST /sketchycnn",
				Tags:        []string{"testing"},
				Url:         "http://" + r.Host + "/sketchycnn",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(card)
}
