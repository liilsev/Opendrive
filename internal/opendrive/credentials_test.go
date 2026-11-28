package opendrive

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func testCredentialCipher(t *testing.T) *CredentialCipher {
	t.Helper()
	c, err := NewCredentialCipher(bytes.Repeat([]byte{0x42}, credentialKeySize))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCredentialCipherRoundTrip(t *testing.T) {
	c := testCredentialCipher(t)
	want := []byte("provider-refresh-token")
	encoded, err := c.Encrypt(want)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains([]byte(encoded), want) {
		t.Fatal("ciphertext contains plaintext")
	}
	got, err := c.Decrypt(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("decrypted value = %q, want %q", got, want)
	}
}

func TestCredentialCipherUsesFreshNonce(t *testing.T) {
	c := testCredentialCipher(t)
	a, err := c.Encrypt([]byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.Encrypt([]byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("encrypting identical plaintext twice produced identical ciphertext")
	}
}

func TestCredentialCipherRejectsTamperingAndWrongKey(t *testing.T) {
	c := testCredentialCipher(t)
	encoded, err := c.Encrypt([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(encoded[len(CredentialCiphertextVersion):])
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xff
	tampered := CredentialCiphertextVersion + base64.StdEncoding.EncodeToString(raw)
	if _, err := c.Decrypt(tampered); err == nil {
		t.Fatal("tampered ciphertext was accepted")
	}

	wrong, err := NewCredentialCipher(bytes.Repeat([]byte{0x24}, credentialKeySize))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wrong.Decrypt(encoded); err == nil {
		t.Fatal("ciphertext decrypted with wrong key")
	}
}

func TestCredentialCipherRejectsMalformedInputs(t *testing.T) {
	if _, err := NewCredentialCipher([]byte("short")); err == nil {
		t.Fatal("short key was accepted")
	}
	if _, err := ParseCredentialKey("not-base64"); err == nil {
		t.Fatal("malformed key was accepted")
	}
	if _, err := ParseCredentialKey(base64.StdEncoding.EncodeToString([]byte("short"))); err == nil {
		t.Fatal("wrong-length decoded key was accepted")
	}
	c := testCredentialCipher(t)
	for _, input := range []string{"", "odc2:abc", CredentialCiphertextVersion + "%%%", CredentialCiphertextVersion + "AA=="} {
		if _, err := c.Decrypt(input); err == nil {
			t.Fatalf("malformed ciphertext %q was accepted", input)
		}
	}
}
