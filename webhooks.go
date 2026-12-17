// Hand-written (kept on regeneration via .openapi-generator-ignore).

package addressproofs

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

// ErrInvalidWebhookSignature is returned when a webhook's signature doesn't check out.
var ErrInvalidWebhookSignature = errors.New("addressproofs: invalid webhook signature")

// VerifyWebhook checks the AddressProofs-Signature header of a webhook request:
// t=<unix seconds>,v1=<hex HMAC-SHA256 of "<t>.<raw body>" keyed with your webhook secret>.
// Pass the body exactly as received. A zero tolerance means 5 minutes.
func VerifyWebhook(rawBody []byte, header, secret string, tolerance time.Duration) error {
	return verifyWebhookAt(rawBody, header, secret, tolerance, time.Now())
}

func verifyWebhookAt(rawBody []byte, header, secret string, tolerance time.Duration, now time.Time) error {
	if tolerance == 0 {
		tolerance = 5 * time.Minute
	}
	var tRaw, v1 string
	for _, part := range strings.Split(header, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch k {
		case "t":
			tRaw = v
		case "v1":
			v1 = v
		}
	}
	t, err := strconv.ParseInt(tRaw, 10, 64)
	if err != nil || len(v1) != 64 {
		return ErrInvalidWebhookSignature
	}
	age := now.Sub(time.Unix(t, 0))
	if age > tolerance || age < -tolerance {
		return ErrInvalidWebhookSignature
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(t, 10) + "."))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(v1)) {
		return ErrInvalidWebhookSignature
	}
	return nil
}
