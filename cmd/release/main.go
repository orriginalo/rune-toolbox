// Rune release utilities. Private keys never go into the repository or binary.
package main

import (
	"changeme/internal/updates"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"flag"
	"fmt"
	"os"
)

func main() {
	mode := flag.String("mode", "sign", "keygen, sign or seal")
	key := flag.String("key", "", "private key path")
	pubPath := flag.String("public", "assets/update-public.pem", "public key path")
	input := flag.String("input", "", "artifact path")
	output := flag.String("output", "", "signature or encrypted backup path")
	flag.Parse()
	if err := run(*mode, *key, *pubPath, *input, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(mode, key, pubPath, input, output string) error {
	if mode == "keygen" {
		if _, err := os.Stat(pubPath); !os.IsNotExist(err) {
			return fmt.Errorf("public key exists; refusing to rotate trust root")
		}
		pub, private, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		privateDER, _ := x509.MarshalPKCS8PrivateKey(private)
		publicDER, _ := x509.MarshalPKIXPublicKey(pub)
		if err = os.WriteFile(key, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER}), 0600); err != nil {
			return err
		}
		return os.WriteFile(pubPath, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER}), 0644)
	}
	data, err := os.ReadFile(key)
	if err != nil {
		return err
	}
	if mode == "seal" {
		encrypted, err := updates.Protect(data)
		if err != nil {
			return err
		}
		return os.WriteFile(output, encrypted, 0600)
	}
	if mode != "sign" {
		return fmt.Errorf("unknown release mode")
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return fmt.Errorf("invalid private PEM")
	}
	value, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return err
	}
	private, ok := value.(ed25519.PrivateKey)
	if !ok {
		return fmt.Errorf("key must be Ed25519")
	}
	pubData, err := os.ReadFile(pubPath)
	if err != nil {
		return err
	}
	pubBlock, _ := pem.Decode(pubData)
	if pubBlock == nil {
		return fmt.Errorf("invalid public PEM")
	}
	public, err := x509.ParsePKIXPublicKey(pubBlock.Bytes)
	if err != nil {
		return err
	}
	expected, ok := public.(ed25519.PublicKey)
	if !ok || !private.Public().(ed25519.PublicKey).Equal(expected) {
		return fmt.Errorf("signing key differs from embedded public key")
	}
	artifact, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(artifact)
	signature := ed25519.Sign(private, sum[:])
	return os.WriteFile(output, []byte(base64.StdEncoding.EncodeToString(signature)+"\n"), 0644)
}
