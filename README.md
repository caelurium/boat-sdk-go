# boat-sdk-go

Go client for the [Boat VM API](https://docs.boat.dev/openapi/boat-v1.yaml).
Uses the Go 1.26 standard library. `boat.Client` provides common VM operations;
`client.API()` exposes all v1 HTTP operations using the same credentials.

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
unchanged, or range over `client.AllSandboxes(ctx, opts)` for `(vm, err)`
pairs. Collect matching IDs before deleting. Use `GetSandbox` to check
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
with `GetDeletion` or call `WaitDeletion(ctx, op.ID)`.

Use `errors.As` with `*boat.HTTPError` for `Status`, `Code`, `RequestID`
and `RetryAfter`. A 401 needs authentication and a 403 indicates restricted
access. Neither means the VM disappeared. Only `errors.Is(err,
boat.ErrSandboxNotFound)` from a sandbox lookup indicates a recognized
not-found response in the selected account. Handle other errors separately.
The client does not replay commands after an auth or transport error.

### Full v1 API

Import `github.com/caelurium/boat-sdk-go/api` for [wire models](api).
Each method documents its HTTP route. For example,
to stop a VM only if Boat can retain its disk:

```go
v1 := client.API()
result, err := v1.Stop(ctx, id, api.StopRequest{
    RequireDiskRetention: new(true),
})
if err != nil { return err }
if result.Operation != nil {
    _, err = client.WaitStop(ctx, id, result.Operation.ID)
    if err != nil { return err }
}
```

For optional request fields, `nil` omits a pointer, `new(false)` sends
false, and a non-nil empty slice sends `[]`. For nullable fields, leave
the zero value to omit, use `api.Value(600)` to set a TTL, or explicitly
send `api.Null[int]()` to disable auto-stop. Untagged unions such as
`api.CreateSandboxRequest.Env` take `json.RawMessage`.

| Task | Methods on `client.API()` |
| --- | --- |
| [Account](api_account.go), [limits](api_limits.go) and [usage](api_usage.go) | `Me`, `ListOrganizations`, `Limits`, `UsageByLabel`, `Spend` |
| [Lifecycle](api_sandboxes.go) | `Create`, `Update`, `Stop`, `Resume`, `Fork`, `GetStop` |
| [Commands](api_commands.go) | `Command`, `StartCommand`, `CommandStatus`, `AttachCommand`, `StopCommand` |
| [Files](api_files.go), [snapshots](api_snapshots.go) and [saved snapshots](api_saved_snapshots.go) | `ListFiles`, `CreateUploadURL`, `SaveSavedSnapshot`, `GetSnapshotTree`, `GetSnapshotFile` |
| [Access](api_access.go) | `GetCallerAddress`, `SSHKey`, `HostPort`, `Desktop`, `OpenTerminal` |
| [Agents](api_agents.go) and [AI settings](api_ai.go) | `Prompt`, `Steer`, `Events`, `EventsStream`, `GetAIProxy` |
| [Environments](api_environments.go), [repositories](api_repositories.go) and [CI](api_ci.go) | `Environments`, `SetEnvironmentVar`, `Repos`, `GetCIOverview` |
| [Credentials](api_credentials.go), [API keys](api_keys.go) and [customer keys](api_customer_keys.go) | `ListCredentialProfiles`, `APIKeys`, `GetCustomerKey` |
| [Webhooks](api_webhooks.go) and [telemetry](api_telemetry.go) | `ListWebhooks`, `CreateWebhook`, `GetTelemetry` |

`client.ReadFile` and `client.WriteFile` handle binary data up to 5 MiB.
For streaming downloads, close `download.Body`. The ticket-only snapshot
download method omits bearer and organization headers. Keep signed URLs,
credentials and response bodies out of logs. Customer-held key endpoints
transport wire values; callers supply any required sealed payloads.

`StreamCommand`, `AttachCommand` and `EventsStream` return a stream. Call
`Next()` until a terminal frame, then `Close()`. Inspect `error`, `exit`,
`done` or `reconnect` before treating the operation as successful. Resume
from the returned offsets or cursor on reconnect. A truncated stream returns
`io.ErrUnexpectedEOF`. For event polling, pass the previous `ETag` as
`IfNoneMatch`; `*boat.HTTPError` status 304 means unchanged.

For incoming [webhooks](https://docs.boat.dev/webhooks), pass the exact
request bytes to `boat.VerifyWebhook(r.Header, body, secret, time.Now())`.
Deduplicate accepted events by `event.ID` before acting on them.
