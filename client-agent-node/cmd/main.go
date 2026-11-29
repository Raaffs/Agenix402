package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"qore402/chain"
	"qore402/config"

	qorpqc "github.com/qorechain/qorechain-pqc/go"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/authenticator"
)

func main() {
	cfg, err := config.Load(".env")
	if err != nil {
		log.Fatal(err)
	}

	conn, err := chain.Dial(cfg)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := conn.Ping(ctx); err != nil {
		log.Printf("ping warning (%s): %v", cfg.Target, err)
	}
	fmt.Printf("Connected target=%s chain_id=%s\n", cfg.Target, conn.ChainID())

	if cfg.MLDSASeed == "" {
		return
	}

	seed, err := hex.DecodeString(cfg.MLDSASeed)
	if err != nil {
		log.Fatalf("decode QORE_MLDSA_SEED_HEX: %v", err)
	}

	pk, sk, err := qorpqc.MLDSA.KeygenFromSeed(seed)
	if err != nil {
		log.Fatalf("ml-dsa keygen: %v", err)
	}

	msg := []byte("ping-qorechain")
	sig, err := qorpqc.MLDSA.Sign(sk, msg)
	if err != nil {
		log.Fatalf("ml-dsa sign: %v", err)
	}
	authenticator.LinkAuthenticatorMsgs(authenticator.LinkParams{})
	fmt.Printf("ML-DSA-87 pk_bytes=%d sig_bytes=%d valid=%v\n",
		len(pk), len(sig), qorpqc.MLDSA.Verify(pk, msg, sig))
}