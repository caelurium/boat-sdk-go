package boat

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestVerifyWebhook(t *testing.T) {
	const id = "evt_0123456789abcdef0123456789abcdef"
	const secret = "whsec_example"
	now := time.Unix(1800000000, 0)
	body := []byte(`{"id":"` + id + `", "type":"sandbox.ready","data":{"sandbox":{"id":"vm"}}}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(id + ".1800000000."))
	mac.Write(body)
	h := http.Header{}
	h.Set("X-Ascii-Delivery", id)
	h.Set("X-Ascii-Timestamp", "1800000000")
	h.Set("X-Ascii-Event", "sandbox.ready")
	h.Set("X-Ascii-Signature", fmt.Sprintf("v1=%x", mac.Sum(nil)))
	event, err := VerifyWebhook(h, body, secret, now)
	if err != nil || event.Data.Sandbox.ID != "vm" {
		t.Fatal(event, err)
	}
	for _, offset := range []time.Duration{-301 * time.Second, 301 * time.Second} {
		if _, err := VerifyWebhook(h, body, secret, now.Add(offset)); !errors.Is(err, ErrInvalidWebhook) {
			t.Fatal(err)
		}
	}
	if _, err := VerifyWebhook(h, append(body, ' '), secret, now); !errors.Is(err, ErrInvalidWebhook) {
		t.Fatal("accepted modified bytes")
	}
	h.Set("X-Ascii-Event", "sandbox.error")
	if _, err := VerifyWebhook(h, body, secret, now); !errors.Is(err, ErrInvalidWebhook) {
		t.Fatal("accepted wrong event type")
	}
	h.Set("X-Ascii-Event", "sandbox.ready")
	h.Add("X-Ascii-Signature", "v1=bad")
	if _, err := VerifyWebhook(h, body, secret, now); !errors.Is(err, ErrInvalidWebhook) {
		t.Fatal("accepted duplicate signature")
	}
}

func TestWebhookSecretRedaction(t *testing.T) {
	secret := api.WebhookSecretResponse{Secret: "sensitive"}
	if strings.Contains(fmt.Sprintf("%+v %#v", secret, secret), "sensitive") {
		t.Fatal("logged secret")
	}
}
