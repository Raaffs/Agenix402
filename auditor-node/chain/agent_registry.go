package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"qore402/common/contracts/agentregistry"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// ErrAgentNotRegistered is returned when an agent is not present in AgentRegistry.agents.
var ErrAgentNotRegistered = errors.New("agent not registered")

// AgentRegistration is the on-chain agent record stored in AgentRegistry.agents.
type AgentRegistration struct {
	Agent           common.Address
	RiskScore       *big.Int
	TrustScore      *big.Int
	MldsaPubKeyHash [32]byte
	MldsaSigHash    [32]byte
}

func (q *ClientConn) newAgentRegistry(ctx context.Context, registryAddr common.Address) (*agentregistry.AgentRegistry, *ethclient.Client, error) {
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

// GetAgentRegistration reads the agent record from the AgentRegistry.agents mapping.
func (q *ClientConn) GetAgentRegistration(
	ctx context.Context,
	registryAddr common.Address,
	agentAddr common.Address,
) (*AgentRegistration, error) {
	reg, ethClient, err := q.newAgentRegistry(ctx, registryAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()

	rec, err := reg.Agents(&bind.CallOpts{Context: ctx}, agentAddr)
	if err != nil {
		return nil, fmt.Errorf("query agents[%s]: %w", agentAddr.Hex(), err)
	}
	if rec.Agent == (common.Address{}) {
		return nil, fmt.Errorf("%w: %s", ErrAgentNotRegistered, agentAddr.Hex())
	}
	return &AgentRegistration{
		Agent:           rec.Agent,
		RiskScore:       rec.RiskScore,
		TrustScore:      rec.TrustScore,
		MldsaPubKeyHash: rec.MldsaPubKeyHash,
		MldsaSigHash:    rec.MldsaSigHash,
	}, nil
}
