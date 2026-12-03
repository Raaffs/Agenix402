package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Target              string // "localnet" or "testnet"
	REST                string
	RPC                 string
	EVM                 string
	EVMWS               string
	MLDSASeed           string
	Mnemonic            string
	AgentRegistryAddr   string
	AuditorRegistryAddr string
	TxChannelAddr       string
}

func Load(envFile string) (Config, error) {
	if err := loadDotEnvIfExists(envFile); err != nil {
		return Config{}, fmt.Errorf("load env file %s: %w", envFile, err)
	}

	target := strings.ToLower(strings.TrimSpace(getEnvDefault("QORE_TARGET", "localnet")))
	var cfg Config

	switch target {
	case "testnet", "qorechain-diana":
		cfg = Config{
			Target: "testnet",
			REST:   getEnvDefault("QORE_REST_URL", "https://api-testnet.qore.host"),
			RPC:    getEnvDefault("QORE_RPC_URL", "https://rpc-testnet.qore.host"),
			EVM:    getEnvDefault("QORE_EVM_URL", "https://evm-testnet.qore.host"),
			EVMWS:  getEnvDefault("QORE_EVM_WS_URL", "wss://evm-ws-testnet.qore.host"),
		}
	case "localnet", "local", "qorechain-devnet", "":
		cfg = Config{
			Target: "localnet",
			REST:   getEnvDefault("QORE_REST_URL", "http://localhost:1317"),
			RPC:    getEnvDefault("QORE_RPC_URL", "http://localhost:26657"),
			EVM:    getEnvDefault("QORE_EVM_URL", "http://localhost:8545"),
			EVMWS:  getEnvDefault("QORE_EVM_WS_URL", "ws://localhost:8546"),
		}
	default:
		return Config{}, fmt.Errorf("unsupported QORE_TARGET %q (use localnet or testnet)", target)
	}

	cfg.MLDSASeed = strings.TrimSpace(os.Getenv("QORE_MLDSA_SEED_HEX"))
	cfg.Mnemonic = strings.TrimSpace(os.Getenv("QORE_MNEMONIC"))
	cfg.AgentRegistryAddr = strings.TrimSpace(os.Getenv("AGENT_REGISTRY_ADDR"))
	cfg.AuditorRegistryAddr = strings.TrimSpace(os.Getenv("AUDITOR_REGISTRY_ADDR"))
	cfg.TxChannelAddr = strings.TrimSpace(os.Getenv("TX_CHANNEL_ADDR"))
	return cfg, nil
}

func getEnvDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func loadDotEnvIfExists(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)

		// Shell environment variables take precedence over .env
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}
