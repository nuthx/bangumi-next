package bangumi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	HTTP  *http.Client
	Cache string
}

func NewClient(cache string) Client { return Client{&http.Client{Timeout: 15 * time.Second}, cache} }

func (c Client) request(ctx context.Context, method, address string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "nuthx/bangumi-next")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("%s %s", req.Host, res.Status)
	}
	if b, ok := out.(*[]byte); ok {
		*b, err = io.ReadAll(res.Body)
		return err
	}
	return json.NewDecoder(res.Body).Decode(out)
}
