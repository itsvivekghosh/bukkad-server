package storage

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"
	"time"
)

func generateTestKey(t *testing.T) (string, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	return string(pemBytes), "test-key-pair"
}

func TestCloudFrontSignURL(t *testing.T) {
	pemStr, keyPair := generateTestKey(t)
	signer, err := NewCloudFrontSigner(CloudFrontConfig{
		DistributionDomain: "https://d123.cloudfront.net",
		KeyPairID:          keyPair,
		PrivateKeyPEM:      pemStr,
		ExpiresIn:          time.Hour,
	})
	if err != nil {
		t.Fatalf("new signer: %v", err)
	}
	url, err := signer.SignURL("/images/foo.jpg")
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if !strings.HasPrefix(url, "https://d123.cloudfront.net/images/foo.jpg?") {
		t.Fatalf("unexpected url: %s", url)
	}
	for _, want := range []string{"Policy=", "KeyPairId=" + keyPair, "Signature="} {
		if !strings.Contains(url, want) {
			t.Fatalf("url missing %q: %s", want, url)
		}
	}
}

func TestCloudFrontSignURLMissingConfig(t *testing.T) {
	if _, err := NewCloudFrontSigner(CloudFrontConfig{}); err == nil {
		t.Fatal("expected error for empty config")
	}
}

func TestCloudFrontSignURLAddsLeadingSlash(t *testing.T) {
	pemStr, keyPair := generateTestKey(t)
	signer, _ := NewCloudFrontSigner(CloudFrontConfig{
		DistributionDomain: "https://d.cloudfront.net",
		KeyPairID:          keyPair,
		PrivateKeyPEM:      pemStr,
	})
	url, err := signer.SignURL("no-slash.png")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "/no-slash.png") {
		t.Fatalf("expected leading slash: %s", url)
	}
}