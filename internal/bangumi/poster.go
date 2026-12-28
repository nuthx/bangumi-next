package bangumi

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
)

func (c Client) poster(ctx context.Context, id int, address string) []byte {
	if address == "" {
		return nil
	}
	p := filepath.Join(c.Cache, strconv.Itoa(id)+".jpg")
	if data, err := os.ReadFile(p); err == nil {
		return data
	}
	var data []byte
	if c.request(ctx, "GET", address, nil, &data) != nil {
		return nil
	}
	if os.MkdirAll(c.Cache, 0755) == nil {
		_ = os.WriteFile(p, data, 0644)
	}
	return data
}
