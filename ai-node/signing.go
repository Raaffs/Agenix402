package main

import (
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

func expectedAmount(callIndex, basePay int64) string {
	return strconv.FormatInt(callIndex*basePay, 10)
}

func (s *SessionServer) signOutput(sessionID, txid string, callCount int64, amount, denom, result string) (SignedOutput, error) {
	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s", sessionID, txid, callCount, amount, denom, result, s.acc))
	sig, err := pqc.PQCSign(s.keypair.SecretKey, msg)
	if err != nil {
		return SignedOutput{}, err
	}

	return SignedOutput{
		SessionID:    sessionID,
		TxID:         txid,
		CallCount:    callCount,
		Amount:       amount,
		Denom:        denom,
		Result:       result,
		ServerPubKey: hex.EncodeToString(s.keypair.PublicKey),
		ServerSigHex: hex.EncodeToString(sig),
		Address:      s.acc,
	}, nil
}
