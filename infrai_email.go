package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const infraiBaseURL = "https://api.infrai.cc"
const emailSendCapability = "email.send"

type InfraiEmailClient struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
	Sleep   func(context.Context, time.Duration) error
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type sendResult struct {
	MessageID string `json:"message_id"`
}

func (c *InfraiEmailClient) Send(ctx context.Context, intent EmailIntent, idempotencyKey string) (string, error) {
	_ = emailSendCapability
	body := struct {
		To      string `json:"to"`
		Subject string `json:"subject"`
		HTML    string `json:"html"`
	}{intent.To, intent.Subject, intent.HTML}
	encoded, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	reply, err := c.call(ctx, http.MethodPost, "/v1/email/send", encoded, idempotencyKey)
	if err != nil {
		return "", err
	}
	var result sendResult
	if err := json.Unmarshal(reply.Data, &result); err != nil {
		return "", fmt.Errorf("decode send result: %w", err)
	}
	if result.MessageID == "" {
		return "", fmt.Errorf("send result omitted message_id")
	}
	return result.MessageID, nil
}

func (c *InfraiEmailClient) Get(ctx context.Context, messageID string) (json.RawMessage, error) {
	reply, err := c.call(ctx, http.MethodGet, "/v1/email/get/"+url.PathEscape(messageID), nil, "")
	if err != nil {
		return nil, err
	}
	return reply.Data, nil
}

func (c *InfraiEmailClient) call(ctx context.Context, method, path string, body []byte, idempotencyKey string) (envelope, error) {
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	sleep := c.Sleep
	if sleep == nil {
		sleep = sleepContext
	}

	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+path, bytes.NewReader(body))
		if err != nil {
			return envelope{}, err
		}
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}

		res, err := httpClient.Do(req)
		if err != nil {
			return envelope{}, fmt.Errorf("email request: %w", err)
		}
		raw, readErr := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		res.Body.Close()
		if readErr != nil {
			return envelope{}, fmt.Errorf("read email response: %w", readErr)
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < 3 {
			delay := retryDelay(res.Header.Get("Retry-After"), attempt)
			if err := sleep(ctx, delay); err != nil {
				return envelope{}, err
			}
			continue
		}

		var reply envelope
		if err := json.Unmarshal(raw, &reply); err != nil {
			return envelope{}, fmt.Errorf("decode email response (HTTP %d): %w", res.StatusCode, err)
		}
		if !reply.OK {
			return envelope{}, fmt.Errorf("email API rejected request (HTTP %d): %s", res.StatusCode, compactError(reply.Error))
		}
		return reply, nil
	}
	return envelope{}, fmt.Errorf("email request exhausted retries")
}

func retryDelay(header string, attempt int) time.Duration {
	if seconds, err := strconv.Atoi(header); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	return time.Duration(1<<attempt) * 250 * time.Millisecond
}

func compactError(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return "unspecified error"
	}
	return string(raw)
}

func sleepContext(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
