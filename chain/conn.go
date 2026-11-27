package chain

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/client"
	"qore402/chain/config"
)

type Conn interface {
	ChainID() string
	Ping(ctx context.Context) error
	Config() config.Config
}

type qoreConn struct {
	cfg  config.Config
	sdk  *client.Client
	http *http.Client
}

func Dial(cfg config.Config) (Conn, error) {
	c, err := client.CreateClient(client.Options{
		Network: cfg.Target,
		Endpoints: client.EndpointOverrides{
			REST:  cfg.REST,
			RPC:   cfg.RPC,
			EVMWS: cfg.EVMWS,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", cfg.Target, err)
	}

	return &qoreConn{
		cfg:  cfg,
		sdk:  c,
		http: &http.Client{Timeout: 5 * time.Second},
	}, nil
}

func (q *qoreConn) Config() config.Config {
	return q.cfg
}

func (q *qoreConn) ChainID() string {
	return q.sdk.Network.ChainID
}

func (q *qoreConn) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, q.cfg.RPC+"/status", nil)
	if err != nil {
		return err
	}
	resp, err := q.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("rpc /status returned %d", resp.StatusCode)
	}
	return nil
}