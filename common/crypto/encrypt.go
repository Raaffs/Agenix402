package crypto

import (
	qoreseal "github.com/qorechain/qoreseal/go"
)

const (
	// X402Purpose is the QoreSeal KDF purpose for x402 HTTP payloads.
	X402Purpose = "x402"

	// HeaderMLKEMEncrypted indicates the HTTP payload (and PAYMENT-SIGNATURE) is ML-KEM sealed.
	HeaderMLKEMEncrypted = "X-MLKEM-Encrypted"

	// HeaderMLKEMPublicKey carries the sender's base64-encoded ML-KEM-1024 public key.
	HeaderMLKEMPublicKey = "X-MLKEM-Public-Key"
)

// DeriveKEMKeys derives a deterministic ML-KEM-1024 / X25519 key pair from a BIP-39 mnemonic and index.
func DeriveKEMKeys(mnemonic string, index uint32) (qoreseal.SealKeyPair, error) {
	return qoreseal.DeriveSealKeys(mnemonic, qoreseal.MnemonicOptions{Index: index})
}

// Encrypt seals msg to the given ML-KEM public keys using QoreSeal ModeMlkem.
func Encrypt(
	pubKeys [][]byte,
	msg []byte,
	purpose,
	chainID string,
) ([]byte, error) {
	return encrypt(pubKeys, msg, purpose, chainID)
}

// Decrypt opens a QoreSeal envelope using the recipient's SealKeyPair.
func Decrypt(
	keys qoreseal.SealKeyPair,
	envelope []byte,
	purpose,
	chainID string,
) ([]byte, error) {
	return qoreseal.Open(qoreseal.OpenArgs{
		ChainID:  chainID,
		Purpose:  purpose,
		Envelope: envelope,
		Keys:     keys,
	})
}

func encrypt(
	pubKeys [][]byte,
	msg []byte,
	purpose,
	chainID string,
) ([]byte, error) {
	recipients := make([]qoreseal.SealRecipient, 0, len(pubKeys))
	for _, pubKey := range pubKeys {
		recipients = append(recipients, qoreseal.SealRecipient{
			MlkemPublicKey: pubKey,
		})
	}
	return qoreseal.Seal(qoreseal.SealArgs{
		ChainID:    chainID,
		Purpose:    purpose,
		Plaintext:  msg,
		Mode:       qoreseal.ModeMlkem,
		Recipients: recipients,
	})
}
