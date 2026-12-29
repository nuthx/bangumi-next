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
	HTTP     *http.Client
	Cache    string
	StoreBox *StoreBox
}

func NewClient(cache string, box *StoreBox) Client {
	return Client{
		HTTP:     &http.Client{Timeout: 15 * time.Second},
		Cache:    cache,
		StoreBox: box,
	}
}

func (c Client) store() *Store {
	return c.StoreBox.Get()
}

func (c Client) RecognizeFolder(folder string) RecognizeResult {
	s := c.store()
	if s == nil {
		return RecognizeResult{Lang: LangLatin}
	}
	return s.RecognizeFolder(folder)
}

func (c Client) AnalysisReady() bool {
	s := c.store()
	return s != nil && s.AnalysisReady()
}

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
