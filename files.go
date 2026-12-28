package boat

import (
	"context"
	"encoding/base64"
	"errors"

	"github.com/caelurium/boat-sdk-go/api"
)

// ReadFile reads up to 5 MiB without converting binary data to UTF-8.
func (c *Client) ReadFile(ctx context.Context, sandboxID, path string) ([]byte, error) {
	result, err := c.API().ReadFile(ctx, sandboxID, api.ReadFileParams{Path: path, Encoding: "base64"})
	if err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(result.Content)
	if err != nil || !result.Success || result.Encoding != "base64" || len(data) != result.Size {
		return nil, ErrInvalidResponse
	}
	return data, nil
}

// WriteFile writes up to 5 MiB of binary or text data to a sandbox.
func (c *Client) WriteFile(ctx context.Context, sandboxID, path string, data []byte) error {
	if len(data) > 5<<20 {
		return errors.New("boat: file exceeds 5 MiB; use API.CreateUploadURL")
	}
	result, err := c.API().WriteFile(ctx, sandboxID, api.FileWriteRequest{
		Path: path, Content: base64.StdEncoding.EncodeToString(data), Encoding: new("base64"),
	})
	if err != nil {
		return err
	}
	if !result.Success || result.Size != len(data) {
		return ErrInvalidResponse
	}
	return nil
}
