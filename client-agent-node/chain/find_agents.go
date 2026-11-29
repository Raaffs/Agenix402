package chain

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"qore402/chain/agentregistry"
)

type AgentCard struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Skills      []string `json:"skills,omitempty"`
}

type RegisteredAgent struct {
	Agent        common.Address
	Score        *big.Int
	TrustScore   *big.Int
	AgentCardURI string
}

func (q *qoreConn) newAgentRegistry(ctx context.Context, registryAddr common.Address) (*agentregistry.AgentRegistry, *ethclient.Client, error) {
	ethClient, err := ethclient.DialContext(ctx, q.cfg.EVM)
	if err != nil {
		return nil, nil, fmt.Errorf("dial evm %s: %w", q.cfg.EVM, err)
	}

	reg, err := agentregistry.NewAgentRegistry(registryAddr, ethClient)
	if err != nil {
		ethClient.Close()
		return nil, nil, fmt.Errorf("bind AgentRegistry %s: %w", registryAddr.Hex(), err)
	}

	return reg, ethClient, nil
}

// FindRegisteredAgents queries AgentRegistered events from AgentRegistry and
// enriches each agent with its latest on-chain trust score.
func (q *qoreConn) FindRegisteredAgents(
	ctx context.Context,
	 registryAddr common.Address, 
	 startBlock uint64, 
	 endBlock *uint64,
	 ) ([]RegisteredAgent, error) {
		
	reg, ethClient, err := q.newAgentRegistry(ctx, registryAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()

	it, err := reg.FilterAgentRegistered(&bind.FilterOpts{
		Start:   startBlock,
		End:     endBlock,
		Context: ctx,
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("filter AgentRegistered: %w", err)
	}
	defer it.Close()

	var agents []RegisteredAgent
	for it.Next() {
		ev := it.Event
		trustScore, err := reg.GetLatestAgentTrustScore(&bind.CallOpts{Context: ctx}, ev.Agent)
		if err != nil {
			return nil, fmt.Errorf("getLatestAgentTrustScore for %s: %w", ev.Agent.Hex(), err)
		}

		agents = append(agents, RegisteredAgent{
			Agent:        ev.Agent,
			Score:        ev.Score,
			TrustScore:   trustScore,
			AgentCardURI: ev.AgentCardURI,
		})
	}
	if err := it.Error(); err != nil {
		return nil, fmt.Errorf("iterate AgentRegistered: %w", err)
	}

	return agents, nil
}

// GetLatestAgentTrustScore calls getLatestAgentTrustScore(agent) on AgentRegistry.
func (q *qoreConn) GetLatestAgentTrustScore(ctx context.Context, registryAddr, agentAddr common.Address) (*big.Int, error) {
	reg, ethClient, err := q.newAgentRegistry(ctx, registryAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()

	score, err := reg.GetLatestAgentTrustScore(&bind.CallOpts{Context: ctx}, agentAddr)
	if err != nil {
		return nil, fmt.Errorf("getLatestAgentTrustScore for %s: %w", agentAddr.Hex(), err)
	}
	return score, nil
}
