package client

import (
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
		baseURL: "",
		logger:  logger,
	}
}

func (c *Client) doRequest(req *http.Request) (*http.Response, error) {
	return nil, nil
}
