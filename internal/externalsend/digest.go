package externalsend

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash"

	"github.com/zhangzongchu2019/dingwei/internal/model"
)

const KeyVersion = 1

func hashFields(h hash.Hash, fields ...string) {
	for _, s := range fields {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(s)))
		h.Write(n[:])
		h.Write([]byte(s))
	}
}

// SemanticDigest is independently computed by Hub. The helper's fence digest
// is merely a correlation tag, never authority for the body or metadata.
func SemanticDigest(env model.Envelope) (string, error) {
	meta := map[string]any{}
	for k, v := range env.Meta {
		switch k {
		case "reply_to", "in_reply_to", "reply_policy", "kind", "ipc_body_amr_v1":
			meta[k] = v
		case "external_send_receipt_v1", "external_send_nonce", "external_request_digest":
		default:
			return "", errors.New("external_send_metadata_invalid")
		}
	}
	raw, e := json.Marshal(meta)
	if e != nil {
		return "", errors.New("external_send_metadata_invalid")
	}
	// The source decoder must use UseNumber. Reparse numbers without float64 in
	// this canonicalizer as well; no HTML/number rules need be mirrored by Python.
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var parsed any
	if e = dec.Decode(&parsed); e != nil {
		return "", errors.New("external_send_metadata_invalid")
	}
	canonical, e := json.Marshal(parsed)
	if e != nil {
		return "", errors.New("external_send_metadata_invalid")
	}
	h := sha256.New()
	hashFields(h, "external-send-semantic-v1", env.To, env.Body, string(canonical))
	return hex.EncodeToString(h.Sum(nil)), nil
}
func DeriveKey(secret string) ([]byte, error) {
	if len(secret) < 16 {
		return nil, errors.New("external_send_key_unavailable")
	}
	h := hmac.New(sha256.New, []byte(secret))
	hashFields(h, "external-send-result-v1")
	return h.Sum(nil), nil
}

// PayloadSignature binds the actual rendered/redacted physical payload, not a
// claimed request digest. Client JSON cannot set any of the scope/auth fields.
func PayloadSignature(key []byte, r Record, text string) string {
	h := hmac.New(sha256.New, key)
	hashFields(h, "external-send-result-v1", r.Key.Sender, r.Key.Owner, r.Key.Source, r.JobID, r.SemanticDigest, r.CredentialHash, r.Bot, r.App, r.Tenant, r.Epoch, r.Recipient, r.ChatType, text)
	return hex.EncodeToString(h.Sum(nil))
}
func VerifyPayload(key []byte, r Record, text string) bool {
	return len(key) >= 16 && r.KeyVersion == KeyVersion && ValidDigest(r.PayloadHMAC) && subtle.ConstantTimeCompare([]byte(r.PayloadHMAC), []byte(PayloadSignature(key, r, text))) == 1
}
