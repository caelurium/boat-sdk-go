# boat-sdk-go

Go client for the [Boat VM API](https://docs.boat.dev/openapi/boat-v1.yaml).
Uses the Go 1.26 standard library.

## Installation

```sh
go get github.com/caelurium/boat-sdk-go
```

## Usage

```go
import boat "github.com/caelurium/boat-sdk-go"

// Inside a function with a deadline-bound ctx and a credential from secure storage:
client := &boat.Client{Tokens: boat.StaticToken(apiKey), Org: "personal"}
page, err := client.ListSandboxes(ctx, boat.ListOptions{
    Labels: []string{"nova-lease=" + lease},
})
```

Follow `page.PageInfo.NextCursor` while `HasMore` is true, keeping filters
unchanged. Collect matching IDs before deleting. Use `GetSandbox` to check
an individual lease; a filtered or incomplete page cannot establish absence.

### Public-client sign-in

Register a [Boat OAuth app](https://docs.boat.dev/oauth-apps) without a
secret. Bind a loopback listener before starting sign-in, or use your
registered HTTPS callback. Keep the `Authorization` with the initiating
session. Open `attempt.URL()` in the browser and pass the complete returned
URL to `Exchange` once. Avoid logging callback URLs, forms, or token JSON.

```go
oauth, err := boat.Discover(ctx, clientID, boat.Transport{})
if err != nil { return err }
attempt, err := oauth.Begin("http://localhost:8123/callback",
    "sandbox.read", "sandbox.create", "sandbox.update", "sandbox.delete-own",
    "exec", "network.write")
if err != nil { return err }
callback, err := openBrowserAndWait(ctx, attempt.URL()) // supplied by your app
if err != nil { return err }
pair, err := attempt.Exchange(ctx, callback)
if err != nil { return err }
if err := save(ctx, pair); err != nil { return err }
session := oauth.NewSession(pair, save)
client := &boat.Client{Tokens: session}
```

Users can withhold permissions. Check `pair.HasScope` for each feature
before using it, especially cleanup before creating a VM. `session.Current(ctx)`
returns the latest grants. A scope does not guarantee access to a specific
organization or sandbox. Add `ssh` if using Boat's SSH routes.

Share one `Session` per grant. It refreshes before expiry and calls your
`save(context.Context, boat.Tokens) error` under its lock. Save the whole
pair, expiry and scope atomically in protected storage. On save failure,
retry `Current` on the same session. To disconnect, call `session.Revoke(ctx)`
and remove stored credentials after success.

**Multiple processes:** use one credential broker or implement `boat.TokenSource`
with an exclusive per-grant lock. Lock **before reading**, reload and recheck
expiry, call `oauth.Refresh` only if needed, atomically replace the record,
then unlock. Use the same lock for logout. Locking only the save callback
is too late. Rotation invalidates the old access token immediately. After
an ambiguous failure, a session stops refreshing. Boat allows repeating a
lost refresh request only within one minute; later reuse can disconnect
the grant. Sign in again on `invalid_grant` or when unsure.

For a server-side OAuth app with an HTTPS callback, use
`boat.DiscoverConfidential(ctx, clientID, secret, boat.Transport{})` and
the same PKCE flow. Keep the secret on the server.

### VM operations

See [Go examples](example_test.go) for provisioning, exec, network changes
and cleanup. Creation can incur charges. Set a finite `TTLSeconds` and a
stable idempotency key per create; reuse the same key and body on retries.
Use a deadline for polling. Prefer `SSHEndpoint` when present, otherwise
use `IP` and port 22. `ExtendSandbox` only moves the deadline later.
`DeleteSandbox` confirms irreversible deletion by ID; track its operation
with `GetDeletion` until `completed`.

Use `errors.As` with `*boat.HTTPError` for `Status`, `Code`, `RequestID`
and `RetryAfter`. A 401 needs authentication and a 403 indicates restricted
access. Neither means the VM disappeared. Only `errors.Is(err,
boat.ErrSandboxNotFound)` from a sandbox lookup indicates a recognized
not-found response in the selected account. Handle other errors separately.
The client does not replay commands after an auth or transport error.
