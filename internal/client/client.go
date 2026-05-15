package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

var ErrUnexpectedResponse = errors.New("unexpected server response")

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
	}
}

func (c *Client) List(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/dns", nil)
	if err != nil {
		return nil, fmt.Errorf("create list request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send list request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.decodeError(resp)
	}

	var response listResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("decode list response: %w", err)
	}

	return response.Servers, nil
}

func (c *Client) Add(ctx context.Context, server string) error {
	return c.sendDNSRequest(ctx, http.MethodPost, http.StatusCreated, server)
}

func (c *Client) Remove(ctx context.Context, server string) error {
	return c.sendDNSRequest(ctx, http.MethodDelete, http.StatusNoContent, server)
}

func (c *Client) sendDNSRequest(ctx context.Context, method string, expectedStatus int, server string) error {
	body, err := json.Marshal(serverRequest{Server: server})
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+"/dns", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != expectedStatus {
		return c.decodeError(resp)
	}

	return nil
}

func (c *Client) decodeError(resp *http.Response) error {
	var response errorResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return fmt.Errorf("%w: status %d", ErrUnexpectedResponse, resp.StatusCode)
	}

	if response.Error == "" {
		return fmt.Errorf("%w: status %d", ErrUnexpectedResponse, resp.StatusCode)
	}

	return APIError{
		StatusCode: resp.StatusCode,
		Message:    response.Error,
	}
}

type APIError struct {
	StatusCode int
	Message    string
}

func (e APIError) Error() string {
	return e.Message
}

type serverRequest struct {
	Server string `json:"server"`
}

type listResponse struct {
	Servers []string `json:"servers"`
}

type errorResponse struct {
	Error string `json:"error"`
}
