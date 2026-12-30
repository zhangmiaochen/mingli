package cryptox

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestSealOpenAndAADBinding(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	box, err := NewFromBase64(key)
	if err != nil {
		t.Fatalf("new box: %v", err)
	}
	type payload struct {
		Name string `json:"name"`
	}
	sealed, err := box.SealJSON("profile:p1", payload{Name: "敏感资料"})
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	if strings.Contains(sealed, "敏感资料") || !strings.HasPrefix(sealed, "enc:v1:") {
		t.Fatalf("payload is not encrypted or has unsupported prefix: %q", sealed)
	}
	var decoded payload
	if err := box.OpenJSON("profile:p1", sealed, &decoded); err != nil || decoded.Name != "敏感资料" {
		t.Fatalf("open: value=%+v err=%v", decoded, err)
	}
	if err := box.OpenJSON("profile:p2", sealed, &decoded); err == nil {
		t.Fatal("ciphertext must not decrypt under a different AAD")
	}
	tampered := sealed[:len(sealed)-2] + "AA"
	if err := box.OpenJSON("profile:p1", tampered, &decoded); err == nil {
		t.Fatal("tampered ciphertext must fail authentication")
	}
}

func TestKeyValidation(t *testing.T) {
	if _, err := NewFromBase64("not-base64!"); err == nil {
		t.Fatal("invalid base64 key accepted")
	}
	if _, err := NewFromBase64(base64.StdEncoding.EncodeToString([]byte("short"))); err == nil {
		t.Fatal("short key accepted")
	}
}
