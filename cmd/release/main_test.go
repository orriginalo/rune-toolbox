package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
)

func TestReleaseSignatureMatchesPinnedPublicKey(t *testing.T) {
	dir := t.TempDir()
	key := filepath.Join(dir, "private.pem")
	pub := filepath.Join(dir, "public.pem")
	artifact := filepath.Join(dir, "artifact.exe")
	signature := artifact + ".sig"
	if err := run("keygen", key, pub, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := run("keygen", key, pub, "", ""); err == nil {
		t.Fatal("trust root rotated without consent")
	}
	payload := []byte("release payload")
	os.WriteFile(artifact, payload, 0600)
	if err := run("sign", key, pub, artifact, signature); err != nil {
		t.Fatal(err)
	}
	publicPEM, _ := os.ReadFile(pub)
	block, _ := pem.Decode(publicPEM)
	public, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := os.ReadFile(signature)
	sig, err := base64.StdEncoding.DecodeString(string(encoded))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(payload)
	if !ed25519.Verify(public.(ed25519.PublicKey), sum[:], sig) {
		t.Fatal("release utility produces an incompatible signature")
	}
	otherKey := filepath.Join(dir, "other.pem")
	otherPub := filepath.Join(dir, "other-public.pem")
	if err = run("keygen", otherKey, otherPub, "", ""); err != nil {
		t.Fatal(err)
	}
	if run("sign", otherKey, pub, artifact, signature) == nil {
		t.Fatal("mismatched release key accepted")
	}
}
