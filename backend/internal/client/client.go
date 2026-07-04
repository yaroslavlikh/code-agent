package client

import (
	"context"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/yaroslavlikh/code-agent/backend/internal/logger"
)

type Client struct {
	*http.Client
	baseURL string
	logger  *logger.Logger
}

func NewClient(logger *logger.Logger) *Client {
	transport := &http.Transport{
		MaxIdleConns:        50,
		MaxIdleConnsPerHost: 30,
		IdleConnTimeout:     90 * time.Second,

		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,

		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,

		DisableCompression: false,
	}
	return &Client{
		Client: &http.Client{
			Transport: transport,
			Timeout:   10 * time.Second,
		},
		baseURL: "http://localhost:8080",
		logger:  logger,
	}
}

func (c *Client) Get(ctx context.Context, url string) (*http.Response, error) {
	return c.doRequest(ctx, "GET", url, nil)
}

func (c *Client) Post(ctx context.Context, url string, body io.Reader) (*http.Response, error) {
	return c.doRequest(ctx, "POST", url, body)
}

func (c *Client) doRequest(ctx context.Context, method, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+url, body)
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}
