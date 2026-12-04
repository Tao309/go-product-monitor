package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type Fetcher struct {
	Client *http.Client
}

func NewFetcher() *Fetcher {
	return &Fetcher{
		Client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (f *Fetcher) Fetch(url string) (bytes []byte, error error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	bytes, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return bytes, nil
}
