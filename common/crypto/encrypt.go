package crypto

import (
	qoreseal "github.com/qorechain/qoreseal/go"
)

func encrypt(
	pubKeys [][]byte, 
	msg []byte, 
	purpose, 
	chainID string,
)([]byte,error){
	recipients := make([]qoreseal.SealRecipient, 0, len(pubKeys))
	for _, pubKey := range pubKeys {
		recipients = append(recipients, qoreseal.SealRecipient{
			MlkemPublicKey: pubKey,
		})
	}
	return qoreseal.Seal(qoreseal.SealArgs{
		ChainID: chainID,
		Purpose: purpose,
		Plaintext: msg,
		Mode: qoreseal.ModeMlkem,
		Recipients: recipients,
	})
}