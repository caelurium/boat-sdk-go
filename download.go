package boat

import (
	"context"
	"io"
	"net/http"
)

// Download is a streaming file or tar archive. Close Body when finished.
type Download struct {
	Body   io.ReadCloser
	Header http.Header
	Status int
}

func download(ctx context.Context, a API, e endpoint) (*Download, error) {
	resp, err := a.open(ctx, e, nil)
	if err != nil {
		return nil, err
	}
	return &Download{Body: resp.Body, Header: resp.Header, Status: resp.StatusCode}, nil
}
