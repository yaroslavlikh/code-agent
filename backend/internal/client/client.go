package client

import (
	"bytes"
	"context"
	"encoding/json"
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

func (c *Client) CallOrchestrator(ctx context.Context, requestId, message, workspace, selectedFile string, metadata map[string]string) (string, error) {
	type Request struct {
		RequestID     string            `json:"request_id"`
		Message       string            `json:"message"`
		WorkspaceRoot string            `json:"workspace_root"`
		SelectedFile  string            `json:"selected_file"`
		Metadata      map[string]string `json:"metadata"`
	}

	req := Request{
		RequestID:     requestId,
		Message:       message,
		WorkspaceRoot: workspace,
		SelectedFile:  selectedFile,
		Metadata:      metadata,
	}

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	err := encoder.Encode(req)
	if err != nil {
		return "", err
	}

	resp, err := c.post(ctx, "/q", &buf)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	type Responce struct {
		RequestId string `json:"request_id"`
		Status    string `json:"status"`
	}

	var body_json Responce
	decoder := json.NewDecoder(resp.Body)
	err = decoder.Decode(&body_json)
	if err != nil {
		return "", err
	}

	return body_json.Status, nil
}

func (c *Client) get(ctx context.Context, url string) (*http.Response, error) {
	return c.doRequest(ctx, "GET", url, nil)
}

func (c *Client) post(ctx context.Context, url string, body io.Reader) (*http.Response, error) {
	return c.doRequest(ctx, "POST", url, body)
}

func (c *Client) doRequest(ctx context.Context, method, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+url, body)
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}
