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

func (c *Client) Get(url string) (*http.Response, error) {
	return c.doRequest("GET", url, nil)
}

func (c *Client) Post(url string, body io.Reader) (*http.Response, error) {
	return c.doRequest("POST", url, body)
}

func (c *Client) doRequest(method, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(context.Background(), method, c.baseURL+url, body)
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}
