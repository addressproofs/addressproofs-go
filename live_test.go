// Hand-written (kept on regeneration). Runs only with ADDRESSPROOFS_API_KEY set:
//   ADDRESSPROOFS_API_KEY=ap_live_… ADDRESSPROOFS_BASE_URL=https://addressproofs.com/api/v1 go test -run Live -v
package addressproofs

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestLive(t *testing.T) {
	key := os.Getenv("ADDRESSPROOFS_API_KEY")
	if key == "" {
		t.Skip("ADDRESSPROOFS_API_KEY not set")
	}
	cfg := NewConfiguration()
	if base := os.Getenv("ADDRESSPROOFS_BASE_URL"); base != "" {
		cfg.Servers = ServerConfigurations{{URL: base}}
	}
	client := NewAPIClient(cfg)
	ctx := context.WithValue(context.Background(), ContextAccessToken, key)
	ref := fmt.Sprintf("sdk-go-%d", time.Now().Unix())

	created, _, err := client.VerificationsAPI.CreateVerification(ctx).
		CreateVerificationRequest(CreateVerificationRequest{CustomerRef: ref, Chain: PtrString("bitcoin")}).Execute()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("created %s %v", created.Status, created.Url.IsSet())
	got, _, err := client.VerificationsAPI.GetVerification(ctx, created.Id).Execute()
	if err != nil || got.CustomerRef != ref {
		t.Fatalf("get: %v", err)
	}
	list, _, err := client.VerificationsAPI.ListVerifications(ctx).CustomerRef(ref).Limit(5).Execute()
	if err != nil || len(list.Data) != 1 {
		t.Fatalf("list: %v %d", err, len(list.Data))
	}
	canceled, _, err := client.VerificationsAPI.CancelVerification(ctx, created.Id).Execute()
	if err != nil || canceled.Status != CANCELED {
		t.Fatalf("cancel: %v", err)
	}
	_, resp, err := client.VerificationsAPI.CancelVerification(ctx, created.Id).Execute()
	if err == nil || resp.StatusCode != 409 {
		t.Fatalf("second cancel should be 409, got %v", err)
	}
	t.Log("create, get, list, cancel and a 409 work")
}
