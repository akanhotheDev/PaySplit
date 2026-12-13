package paystack

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
)

func TestVerifyWebhookSignature(t *testing.T) {
	body := []byte(`{"event":"charge.success","data":{"reference":"salary-123"}}`)
	secret := "whsec_test_example"
	now := time.Unix(1760270400, 0)
	timestamp := fmt.Sprintf("%d", now.Unix())

	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))

	header := "t=" + timestamp + ",v1=whk_test:" + signature

	tests := []struct {
		name   string
		body   []byte
		header string
		now    time.Time
		want   bool
	}{
		{"valid signature", body, header, now, true},
		{"modified body", []byte(`{"event":"charge.failed"}`), header, now, false},
		{"missing signature", body, "", now, false},
		{"expired timestamp", body, header, now.Add(6 * time.Minute), false},
		{"future timestamp", body, header, now.Add(-6 * time.Minute), false},
		{"malformed timestamp", body, "t=abc,v1=whk_test:" + signature, now, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := VerifyWebhookSignature(tt.body, tt.header, secret, tt.now); got != tt.want {
				t.Fatalf("VerifyWebhookSignature() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVerifyLegacyWebhookSignature(t *testing.T) {
	body := []byte(`{"event":"charge.success"}`)
	secret := "sk_test_example"

	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))

	if !VerifyLegacyWebhookSignature(body, signature, secret) {
		t.Fatal("expected valid legacy signature to pass")
	}
	if VerifyLegacyWebhookSignature(body, signature, "wrong-secret") {
		t.Fatal("expected wrong secret to fail")
	}
	if VerifyLegacyWebhookSignature(append(body, ' '), signature, secret) {
		t.Fatal("expected modified body to fail")
	}
}
