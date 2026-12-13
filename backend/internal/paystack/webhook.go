package paystack

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

const webhookTolerance = 5 * time.Minute

// VerifyWebhookSignature verifies Paystack's current timestamped signature.
// The raw request body must be passed unchanged.
func VerifyWebhookSignature(
	body []byte,
	header string,
	secret string,
	now time.Time,
) bool {
	if len(body) == 0 || secret == "" || header == "" {
		return false
	}

	var timestamp string
	var signatures []string

	for _, part := range strings.Split(header, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}

		switch key {
		case "t":
			if timestamp != "" {
				return false
			}
			timestamp = value
		case "v1":
			_, signature, ok := strings.Cut(value, ":")
			if ok {
				signatures = append(signatures, signature)
			}
		}
	}

	if timestamp == "" || len(signatures) == 0 {
		return false
	}

	unixTime, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}

	signedAt := time.Unix(unixTime, 0)
	if now.Sub(signedAt) > webhookTolerance ||
		signedAt.Sub(now) > webhookTolerance {
		return false
	}

	message := timestamp + "."
	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	_, _ = mac.Write(body)
	expected := mac.Sum(nil)

	for _, signature := range signatures {
		if len(signature) != sha512.Size*2 {
			continue
		}

		received, err := hex.DecodeString(signature)
		if err != nil {
			continue
		}

		if hmac.Equal(expected, received) {
			return true
		}
	}

	return false
}

// VerifyLegacyWebhookSignature verifies the deprecated X-Paystack-Signature.
func VerifyLegacyWebhookSignature(body []byte, signature string, secret string) bool {
	if len(body) == 0 || secret == "" || len(signature) != sha512.Size*2 {
		return false
	}

	received, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}

	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write(body)

	return hmac.Equal(mac.Sum(nil), received)
}
