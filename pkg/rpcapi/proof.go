package rpcapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

func (r *Request) Sign(key []byte, service string) {
	r.SignedAt = time.Now().Unix()
	r.Proof = hex.EncodeToString(r.mac(key, service))
}

func (r *Request) Verify(key []byte, service string) bool {
	if r == nil || len(key) < 32 {
		return false
	}
	now := time.Now().Unix()
	if r.SignedAt < now-60 || r.SignedAt > now+15 {
		return false
	}
	got, err := hex.DecodeString(r.Proof)
	return err == nil && hmac.Equal(got, r.mac(key, service))
}

func (r *Request) mac(key []byte, service string) []byte {
	// Domain separation: a gateway proof cannot be used as a browser JWT.
	mac := hmac.New(sha256.New, key)
	message, _ := json.Marshal([]any{"xiaotao-rpc-v1", service, r.Operation, r.SignedAt, []byte(r.Payload)})
	mac.Write(message)
	return mac.Sum(nil)
}
