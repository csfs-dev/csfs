package validator

import (
	"bytes"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// dssePAE computes DSSE's Pre-Authentication Encoding of a payload
// (https://github.com/secure-systems-lab/dsse#signature-definition), a
// byte-exact port of lib.mjs's dssePae: "DSSEv1 <len(payloadType)>
// <payloadType> <len(body)> <body>", with every length a decimal byte
// count, not a rune count.
func dssePAE(payloadType string, body []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("DSSEv1 ")
	buf.WriteString(strconv.Itoa(len(payloadType)))
	buf.WriteByte(' ')
	buf.WriteString(payloadType)
	buf.WriteByte(' ')
	buf.WriteString(strconv.Itoa(len(body)))
	buf.WriteByte(' ')
	buf.Write(body)
	return buf.Bytes()
}

// verifySignatures verifies every entry of an evidence envelope's
// signatures array over the DSSE PAE of its (still base64-encoded)
// payload, fail-closed: a missing trusted key for a signature's keyid, or
// a signature that does not verify, is reported immediately as one
// combined signature-verification Error, same as lib.mjs:49-61 (no
// partial success when only some signatures verify).
func verifySignatures(file, payloadType, payloadB64 string, signatures []any, keys map[string]ed25519.PublicKey) Errors {
	bodyBytes, err := base64.StdEncoding.DecodeString(payloadB64)
	if err != nil {
		return Errors{{File: file, Keyword: "signature-verification", InstancePath: "/payload", Message: fmt.Sprintf("payload is not valid base64: %v", err)}}
	}
	pae := dssePAE(payloadType, bodyBytes)
	for _, sigAny := range signatures {
		sig, _ := sigAny.(map[string]any)
		keyid, _ := sig["keyid"].(string)
		sigB64, _ := sig["sig"].(string)

		key, ok := keys[keyid]
		if !ok {
			return Errors{{File: file, Keyword: "signature-verification", InstancePath: "/signatures", Message: fmt.Sprintf("no trusted key for keyid %q (see conformance/keys/ or --keys)", keyid)}}
		}
		sigBytes, err := base64.StdEncoding.DecodeString(sigB64)
		if err != nil || !ed25519.Verify(key, pae, sigBytes) {
			return Errors{{File: file, Keyword: "signature-verification", InstancePath: "/signatures", Message: fmt.Sprintf("signature by keyid %q does not verify against the DSSE pre-authentication encoding of payload", keyid)}}
		}
	}
	return nil
}

// validateEvidenceDoc validates an already-decoded evidence envelope
// document in three steps, mirroring lib.mjs's validateEvidence: the
// envelope against the evidence schema, every signature against keys,
// then the base64-decoded payload against $defs/statement. Each step
// short-circuits on failure, so a fixture can isolate one violation.
func validateEvidenceDoc(file string, lines map[string]int, doc any, keys map[string]ed25519.PublicKey) (Errors, error) {
	envelopeSchema, err := getValidator("evidence")
	if err != nil {
		return nil, err
	}
	if verr := envelopeSchema.Validate(doc); verr != nil {
		ve, ok := verr.(*jsonschema.ValidationError)
		if !ok {
			return nil, verr
		}
		return flattenValidationError(file, "evidence", lines, ve), nil
	}

	m, ok := doc.(map[string]any)
	if !ok {
		return Errors{{File: file, Keyword: "evidence", Message: "evidence document must be a JSON object"}}, nil
	}
	payloadType, _ := m["payloadType"].(string)
	payloadB64, _ := m["payload"].(string)
	sigs, _ := m["signatures"].([]any)

	if errs := verifySignatures(file, payloadType, payloadB64, sigs, keys); len(errs) > 0 {
		return errs, nil
	}

	bodyBytes, err := base64.StdEncoding.DecodeString(payloadB64)
	if err != nil {
		return Errors{{File: file, Keyword: "payload-decode", InstancePath: "/payload", Message: fmt.Sprintf("payload did not decode to base64: %v", err)}}, nil
	}
	var statement any
	if err := json.Unmarshal(bodyBytes, &statement); err != nil {
		return Errors{{File: file, Keyword: "payload-decode", InstancePath: "/payload", Message: fmt.Sprintf("payload did not decode to JSON: %v", err)}}, nil
	}

	statementSchema, err := getValidator("statement")
	if err != nil {
		return nil, err
	}
	if verr := statementSchema.Validate(statement); verr != nil {
		ve, ok := verr.(*jsonschema.ValidationError)
		if !ok {
			return nil, verr
		}
		return flattenValidationError(file, "statement", nil, ve), nil
	}
	return nil, nil
}

var keyidHeaderPattern = regexp.MustCompile(`(?m)^#\s*keyid:\s*(\S+)`)

// LoadPublicKeysDir loads every "*.pub" file in dir as a PEM-encoded
// Ed25519 public key, keyed by the keyid named in a leading
// "# keyid: <id>" header comment line, the same convention
// conformance/keys/*.pub uses (lib.mjs:27-35). It is the CLI's --keys and
// the conformance suite's key-loading path.
func LoadPublicKeysDir(dir string) (map[string]ed25519.PublicKey, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	keys := map[string]ed25519.PublicKey{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".pub") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		m := keyidHeaderPattern.FindSubmatch(data)
		if m == nil {
			return nil, fmt.Errorf(`%s: missing a "# keyid: <id>" header comment`, path)
		}
		keyid := string(m[1])
		block, _ := pem.Decode(data)
		if block == nil {
			return nil, fmt.Errorf("%s: no PEM block found", path)
		}
		pub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		edKey, ok := pub.(ed25519.PublicKey)
		if !ok {
			return nil, fmt.Errorf("%s: not an Ed25519 public key", path)
		}
		keys[keyid] = edKey
	}
	return keys, nil
}
