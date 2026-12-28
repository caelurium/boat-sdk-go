package boat

import (
	"context"
	"strings"

	"github.com/caelurium/boat-sdk-go/api"
)

// Limits: Get Boat limits.
// GET /limits
func (a API) Limits(ctx context.Context, p api.LimitsParams) (*api.LimitsResponse, error) {
	e := route("GET", "limits")
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	e.stringParam("include", strings.Join(p.Include, ","))
	e.stringParam("teamId", p.TeamID)
	return call[api.LimitsResponse](ctx, a, e, nil)
}
