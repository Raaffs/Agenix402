package chain

import (
	"context"
	"fmt"
	"math/big"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	auditor "qore402/chain/auditorregistry"
)

type RegisteredAuditor struct {
	Auditor    common.Address
	TrustScore *big.Int
	BaseModel  string
}

func (q *QoreConn) newAuditorRegistry(ctx context.Context, registryAddr common.Address) (*auditor.AuditorRegistry, *ethclient.Client, error) {
	ethClient, err := ethclient.DialContext(ctx, q.cfg.EVM)
	if err != nil {
		return nil, nil, fmt.Errorf("dial evm %s: %w", q.cfg.EVM, err)
	}
	reg, err := auditor.NewAuditorRegistry(registryAddr, ethClient)
	if err != nil {
		ethClient.Close()
		return nil, nil, fmt.Errorf("bind AuditorRegistry %s: %w", registryAddr.Hex(), err)
	}
	return reg, ethClient, nil
}

// FindRegisteredAuditors queries AuditorRegistered events from AuditorRegistry and
// enriches each auditor with its latest on-chain trust score.
func (q *QoreConn) FindRegisteredAuditors(
	ctx context.Context,
	registryAddr common.Address,
	startBlock uint64,
	endBlock *uint64,
) ([]RegisteredAuditor, error) {

	reg, ethClient, err := q.newAuditorRegistry(ctx, registryAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()

	it, err := reg.FilterAuditorRegistered(&bind.FilterOpts{
		Start:   startBlock,
		End:     endBlock,
		Context: ctx,
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("filter AuditorRegistered: %w", err)
	}
	defer it.Close()

	var auditors []RegisteredAuditor
	for it.Next() {
		ev := it.Event
		trustScore, err := reg.GetLatestAuditorTrustScore(&bind.CallOpts{Context: ctx}, ev.Auditor)
		if err != nil {
			return nil, fmt.Errorf("getLatestAuditorTrustScore for %s: %w", ev.Auditor.Hex(), err)
		}
		auditors = append(auditors, RegisteredAuditor{
			Auditor:    ev.Auditor,
			TrustScore: trustScore,
			BaseModel:  ev.BaseModel,
		})
	}
	if err := it.Error(); err != nil {
		return nil, fmt.Errorf("iterate AuditorRegistered: %w", err)
	}
	return auditors, nil
}

// GetLatestAuditorTrustScore calls getLatestAuditorTrustScore(auditor) on AuditorRegistry.
func (q *QoreConn) GetLatestAuditorTrustScore(ctx context.Context, registryAddr, auditorAddr common.Address) (*big.Int, error) {
	reg, ethClient, err := q.newAuditorRegistry(ctx, registryAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()
	score, err := reg.GetLatestAuditorTrustScore(&bind.CallOpts{Context: ctx}, auditorAddr)
	if err != nil {
		return nil, fmt.Errorf("getLatestAuditorTrustScore for %s: %w", auditorAddr.Hex(), err)
	}
	return score, nil
}
