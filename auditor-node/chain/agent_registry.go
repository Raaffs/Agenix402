package chain

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"auditornode/chain/agentregistry"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// ErrAgentNotRegistered is returned when no AgentRegistered event exists for an agent.
var ErrAgentNotRegistered = errors.New("agent not registered")

// AgentRegistration is the on-chain registration data emitted by AgentRegistry.
type AgentRegistration struct {
	Agent           common.Address
	AgentCardURI    string
	MldsaPubKeyHash [32]byte
	MldsaSigHash    [32]byte
	Block           uint64
}

func (q *QoreConn) newAgentRegistry(ctx context.Context, registryAddr common.Address) (*agentregistry.AgentRegistry, *ethclient.Client, error) {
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

// GetAgentRegistration returns the latest AgentRegistered event for agentAddr.
func (q *QoreConn) GetAgentRegistration(
	ctx context.Context,
	registryAddr common.Address,
	agentAddr common.Address,
	startBlock uint64,
) (*AgentRegistration, error) {
	reg, ethClient, err := q.newAgentRegistry(ctx, registryAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()

	it, err := reg.FilterAgentRegistered(&bind.FilterOpts{
		Start:   startBlock,
		Context: ctx,
	}, []common.Address{agentAddr}, nil)
	if err != nil {
		return nil, fmt.Errorf("filter AgentRegistered for %s: %w", agentAddr.Hex(), err)
	}
	defer it.Close()

	var latest *AgentRegistration
	for it.Next() {
		ev := it.Event
		latest = &AgentRegistration{
			Agent:           ev.Agent,
			AgentCardURI:    ev.AgentCardURI,
			MldsaPubKeyHash: ev.MldsaPubKeyHash,
			MldsaSigHash:    ev.MldsaSigHash,
			Block:           ev.Raw.BlockNumber,
		}
	}
	if err := it.Error(); err != nil {
		return nil, fmt.Errorf("iterate AgentRegistered for %s: %w", agentAddr.Hex(), err)
	}
	if latest == nil {
		return nil, fmt.Errorf("%w: %s", ErrAgentNotRegistered, agentAddr.Hex())
	}
	return latest, nil
}

// EVMChainID returns the chain ID reported by the configured EVM RPC.
func (q *QoreConn) EVMChainID(ctx context.Context) (*big.Int, error) {
	ethClient, err := ethclient.DialContext(ctx, q.cfg.EVM)
	if err != nil {
		return nil, fmt.Errorf("dial evm %s: %w", q.cfg.EVM, err)
	}
	defer ethClient.Close()

	chainID, err := ethClient.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch evm chain id: %w", err)
	}
	return chainID, nil
}
