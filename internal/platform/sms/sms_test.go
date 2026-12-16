package sms

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestEncryption(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	c, err := Encrypt(key, "example-api-key")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(c, "example-api-key") {
		t.Fatal("plaintext exposed")
	}
	p, err := Decrypt(key, c)
	if err != nil || p != "example-api-key" {
		t.Fatalf("decrypt: %v", err)
	}
	if _, err = Decrypt(base64.StdEncoding.EncodeToString([]byte(strings.Repeat("y", 32))), c); err == nil {
		t.Fatal("wrong key accepted")
	}
}
