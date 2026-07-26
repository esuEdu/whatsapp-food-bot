package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const apiVersion = "v22.0"

type Client struct {
	http          *http.Client
	token         string
	phoneNumberID string
	baseURL       string
}

func NewClient(token, phoneNumberID string) *Client {
	return &Client{
		http:          &http.Client{Timeout: 10 * time.Second},
		token:         token,
		phoneNumberID: phoneNumberID,
		baseURL:       fmt.Sprintf("https://graph.facebook.com/%s", apiVersion),
	}
}

func (c *Client) SendText(ctx context.Context, to, body string) error {
	return c.send(ctx, newTextMessage(to, body))
}

func (c *Client) SendList(ctx context.Context, to, header, body, footer, buttonLabel string, sections []Section) error {
	return c.send(ctx, newListMessage(to, header, body, footer, buttonLabel, sections))
}

func (c *Client) SendButtons(ctx context.Context, to, body string, buttons []Button) error {
	if len(buttons) > 3 {
		return fmt.Errorf("whatsapp: button messages support at most 3 buttons, got %d", len(buttons))
	}
	return c.send(ctx, newButtonMessage(to, body, buttons))
}

func (c *Client) SendImage(ctx context.Context, to, imageURL, caption string) error {
	return c.send(ctx, newImageMessage(to, imageURL, caption))
}

func (c *Client) send(ctx context.Context, msg outboundMessage) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("whatsapp: marshal message: %w", err)
	}

	url := fmt.Sprintf("%s/%s/messages", c.baseURL, c.phoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("whatsapp: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("whatsapp: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error struct {
				Message string `json:"message"`
				Code    int    `json:"code"`
			} `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&apiErr)
		return fmt.Errorf("whatsapp: API error %d: %s", apiErr.Error.Code, apiErr.Error.Message)
	}

	return nil
}
