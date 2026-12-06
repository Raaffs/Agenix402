package chain

import (
	"context"
	"fmt"
	"math/big"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"qore402/common/contracts/agentregistry"
	"qore402/common/connection"
)

type RegisteredAgent struct {
	Agent           common.Address
	Score           *big.Int
	TrustScore      *big.Int
	AgentCardURI    string
	MldsaPubKeyHash [32]byte
	MldsaSigHash    [32]byte
}
type ConnClient struct {
	*connection.QoreConn
}

func (q *ConnClient) newAgentRegistry(ctx context.Context, registryAddr common.Address) (*agentregistry.AgentRegistry, *ethclient.Client, error) {
	ethClient, err := ethclient.DialContext(ctx, q.Cfg.EVM)
	if err != nil {
		return nil, nil, fmt.Errorf("dial evm %s: %w", q.Cfg.EVM, err)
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
// GetLatestAgentTrustScore calls getLatestAgentTrustScore(agent) on AgentRegistry.
const maxBlockChunk uint64 = 1000

func (q *ConnClient) FindRegisteredAgents(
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

	var targetEnd uint64
	if endBlock != nil {
		targetEnd = *endBlock
	} else {
		latest, err := ethClient.BlockNumber(ctx)
		if err != nil {
			return nil, fmt.Errorf("get latest block number: %w", err)
		}
		targetEnd = latest
	}

	if startBlock > targetEnd {
		return nil, nil
	}

	var agents []RegisteredAgent

	for from := startBlock; from <= targetEnd; {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// Inclusive [from, to] span of at most 5,000 blocks.
		to := from + maxBlockChunk - 1
		if to > targetEnd {
			to = targetEnd
		}
		toPtr := to

		it, err := reg.FilterAgentRegistered(&bind.FilterOpts{
			Start:   from,
			End:     &toPtr,
			Context: ctx,
		}, nil, nil)
		if err != nil {
			return nil, fmt.Errorf("filter AgentRegistered [%d..%d]: %w", from, to, err)
		}

		for it.Next() {
			ev := it.Event
			trustScore, err := reg.GetLatestAgentTrustScore(&bind.CallOpts{Context: ctx}, ev.Agent)
			if err != nil {
				it.Close()
				return nil, fmt.Errorf("getLatestAgentTrustScore for %s: %w", ev.Agent.Hex(), err)
			}
			agents = append(agents, RegisteredAgent{
				Agent:           ev.Agent,
				Score:           ev.Score,
				TrustScore:      trustScore,
				AgentCardURI:    ev.AgentCardURI,
				MldsaPubKeyHash: ev.MldsaPubKeyHash,
				MldsaSigHash:    ev.MldsaSigHash,
			})
		}

		if err := it.Error(); err != nil {
			it.Close()
			return nil, fmt.Errorf("iterate AgentRegistered [%d..%d]: %w", from, to, err)
		}	
		it.Close()

		if to == targetEnd {
			break
		}
		from = to + 1
	}

	return agents, nil
}

func (q *ConnClient) GetLatestAgentTrustScore(ctx context.Context, registryAddr, agentAddr common.Address) (*big.Int, error) {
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
