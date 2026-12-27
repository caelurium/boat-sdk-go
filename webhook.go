package boat

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/caelurium/boat-sdk-go/api"
)

var ErrInvalidWebhook = errors.New("boat: invalid webhook delivery")
var deliveryID = regexp.MustCompile(`^evt_[a-f0-9]{32}$`)

// VerifyWebhook authenticates a lifecycle event using its exact raw body and
// Boat's signing secret. Attempts more than five minutes from now are rejected.
// Deduplicate accepted events by ID, since Boat retries deliveries.
func VerifyWebhook(headers http.Header, body []byte, secret string, now time.Time) (api.WebhookEvent, error) {
	var event api.WebhookEvent
	for _, name := range []string{"X-Ascii-Delivery", "X-Ascii-Timestamp", "X-Ascii-Signature", "X-Ascii-Event"} {
		if len(headers.Values(name)) != 1 {
			return event, ErrInvalidWebhook
		}
	}
	id := headers.Get("X-Ascii-Delivery")
	stamp := headers.Get("X-Ascii-Timestamp")
	seconds, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil || seconds < now.Unix()-300 || seconds > now.Unix()+300 || !deliveryID.MatchString(id) || secret == "" {
		return event, ErrInvalidWebhook
	}
	sig, ok := strings.CutPrefix(headers.Get("X-Ascii-Signature"), "v1=")
	if !ok || len(sig) != sha256.Size*2 {
		return event, ErrInvalidWebhook
	}
	got, err := hex.DecodeString(sig)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(id + "." + stamp + "."))
	mac.Write(body)
	if err != nil || !hmac.Equal(got, mac.Sum(nil)) {
		return event, ErrInvalidWebhook
	}
	if json.Unmarshal(body, &event) != nil || event.ID != id || event.Type == "" || event.Type != headers.Get("X-Ascii-Event") {
		return api.WebhookEvent{}, ErrInvalidWebhook
	}
	return event, nil
}
