package contracts_test

// vectors/signatures.json fixes the bytes that every Amaru signature covers.
// This test and test/vectors.test.ts prove that two languages agree on them;
// they are not a verifier for production use.

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"testing"
)

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func TestSignatureVectors(t *testing.T) {
	var v struct {
		Domain      string `json:"domain"`
		SeedHex     string `json:"seedHex"`
		PublicKey   string `json:"publicKey"`
		Fingerprint string `json:"publicKeyFingerprint"`
		Cases       []struct {
			Name     string `json:"name"`
			Envelope struct {
				SchemaVersion int            `json:"schemaVersion"`
				EnvelopeType  string         `json:"envelopeType"`
				Payload       map[string]any `json:"payload"`
				Signature     struct {
					Canonicalization string `json:"canonicalization"`
					KeyID            string `json:"keyId"`
					Value            string `json:"value"`
				} `json:"signature"`
			} `json:"envelope"`
			SigningInput string `json:"signingInputBase64url"`
			Verifies     bool   `json:"verifies"`
		} `json:"cases"`
	}
	readJSON(t, "vectors/signatures.json", &v)
	seed, err := hex.DecodeString(v.SeedHex)
	if err != nil {
		t.Fatal(err)
	}
	key := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	if got := base64.RawURLEncoding.EncodeToString(key); got != v.PublicKey {
		t.Fatalf("public key %s, want %s", got, v.PublicKey)
	}
	if sum := sha256.Sum256(key); "sha256:"+hex.EncodeToString(sum[:]) != v.Fingerprint {
		t.Error("the fingerprint is not the SHA-256 of the raw public key")
	}
	for _, c := range v.Cases {
		e := c.Envelope
		// The payload is flat ASCII strings, for which sorted keys without
		// spaces are the RFC 8785 form.
		canonical, err := json.Marshal(e.Payload)
		if err != nil {
			t.Fatal(err)
		}
		input := bytes.Join([][]byte{[]byte(v.Domain), []byte(e.EnvelopeType), []byte(strconv.Itoa(e.SchemaVersion)), []byte(e.Signature.Canonicalization), []byte(e.Signature.KeyID), canonical}, []byte("\n"))
		if c.SigningInput != "" && base64.RawURLEncoding.EncodeToString(input) != c.SigningInput {
			t.Errorf("%s: signing input differs", c.Name)
		}
		signature, err := base64.RawURLEncoding.DecodeString(e.Signature.Value)
		if err != nil {
			t.Fatal(err)
		}
		if got := ed25519.Verify(key, input, signature); got != c.Verifies {
			t.Errorf("%s: verifies = %v, want %v", c.Name, got, c.Verifies)
		}
	}
}

// Implementers refer to conformance cases by id, so ids are unique and stable.
func TestConformanceCasesAreWellFormed(t *testing.T) {
	var doc struct {
		Cases []struct {
			ID           string   `json:"id"`
			Implementers []string `json:"implementers"`
			Case         string   `json:"case"`
			Expected     string   `json:"expected"`
			ADR          []string `json:"adr"`
		} `json:"cases"`
	}
	readJSON(t, "conformance.json", &doc)
	id := regexp.MustCompile(`^[A-Z]{2}-[0-9]{2}$`)
	expected := regexp.MustCompile(`^(reject|fail_closed|accept|once|quarantine|recover)$`)
	implementer := regexp.MustCompile(`^(platform|runtime|host|brain|experience)$`)
	seen := map[string]bool{}
	for _, c := range doc.Cases {
		if seen[c.ID] || !id.MatchString(c.ID) {
			t.Errorf("id %q is repeated or malformed", c.ID)
		}
		seen[c.ID] = true
		if c.Case == "" || !expected.MatchString(c.Expected) || len(c.Implementers) == 0 || len(c.ADR) == 0 {
			t.Errorf("%s is incomplete", c.ID)
		}
		for _, name := range c.Implementers {
			if !implementer.MatchString(name) {
				t.Errorf("%s: unknown implementer %q", c.ID, name)
			}
		}
	}
	if len(seen) == 0 {
		t.Error("no conformance cases")
	}
}
