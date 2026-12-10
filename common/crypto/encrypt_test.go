package crypto

import (
	"bytes"
	"testing"

	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	mnemonic, err := accounts.GenerateMnemonic(128)
	if err != nil {
		t.Fatalf("GenerateMnemonic: %v", err)
	}

	keys, err := DeriveKEMKeys(mnemonic, 0)
	if err != nil {
		t.Fatalf("DeriveKEMKeys: %v", err)
	}

	plaintext := []byte(`{"input":"secret-payload"}`)
	sealed, err := Encrypt([][]byte{keys.MlkemPublicKey}, plaintext, X402Purpose, "qorechain-1")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if bytes.Equal(sealed, plaintext) {
		t.Fatal("sealed output should not equal plaintext")
	}

	opened, err := Decrypt(keys, sealed, X402Purpose, "qorechain-1")
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !bytes.Equal(opened, plaintext) {
		t.Fatalf("Decrypt = %q, want %q", opened, plaintext)
	}

	if _, err := Decrypt(keys, sealed, "wrong-purpose", "qorechain-1"); err == nil {
		t.Fatal("expected Decrypt with wrong purpose to fail")
	}
}
