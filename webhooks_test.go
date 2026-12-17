// Hand-written (kept on regeneration).
package addressproofs

import (
	"testing"
	"time"
)

const (
	testSecret = "whsec_test_secret"
	testT      = 1797333690
	testBody   = `{"id":"whd_test1","type":"webhook.test","created":1797333690,"data":{}}`
	testHeader = "t=1797333690,v1=665efab2b3f3b4deb243ecb0486b959fa4da9d5dac173d52cf1f17d8ac1bc8c7"
)

func TestVerifyWebhook(t *testing.T) {
	now := time.Unix(testT, 0)
	if err := verifyWebhookAt([]byte(testBody), testHeader, testSecret, 0, now); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	for name, c := range map[string]struct {
		body, header, secret string
		now                  time.Time
	}{
		"tampered body": {testBody + " ", testHeader, testSecret, now},
		"wrong secret":  {testBody, testHeader, "nope", now},
		"too old":       {testBody, testHeader, testSecret, now.Add(301 * time.Second)},
		"no header":     {testBody, "", testSecret, now},
	} {
		if err := verifyWebhookAt([]byte(c.body), c.header, c.secret, 0, c.now); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
