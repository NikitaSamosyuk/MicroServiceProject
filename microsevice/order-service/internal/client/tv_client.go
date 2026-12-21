package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type TV struct {
	ID         int64   `json:"id"`
	Brand      string  `json:"brand"`
	Model      string  `json:"model"`
	Diagonal   float64 `json:"diagonal"`
	Price      float64 `json:"price"`
	Stock      int     `json:"stock"`
	Resolution string  `json:"resolution"`
}

type TVClient struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func NewTVClient(baseURL, apiKey string) *TVClient {
	return &TVClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		http: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// ErrTVNotFound — когда tv-service вернул 404
var ErrTVNotFound = errors.New("tv not found")

// ErrInsufficientStock — когда tv-service вернул 409
var ErrInsufficientStock = errors.New("insufficient stock")

func (c *TVClient) GetTV(ctx context.Context, id int64) (*TV, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("%s/api/tv/%d", c.baseURL, id), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrTVNotFound
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tv-service returned %d: %s", resp.StatusCode, string(body))
	}
	var tv TV
	if err := json.NewDecoder(resp.Body).Decode(&tv); err != nil {
		return nil, err
	}
	return &tv, nil
}

// ChangeStock вызывает атомарное изменение остатка в tv-service.
func (c *TVClient) ChangeStock(ctx context.Context, id int64, delta int) (*TV, error) {
	payload := map[string]int{"delta": delta}
	b, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/tv/%d/stock", c.baseURL, id), bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var tv TV
		if err := json.NewDecoder(resp.Body).Decode(&tv); err != nil {
			return nil, err
		}
		return &tv, nil
	case http.StatusNotFound:
		return nil, ErrTVNotFound
	case http.StatusConflict:
		return nil, ErrInsufficientStock
	default:
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tv-service returned %d: %s", resp.StatusCode, string(body))
	}
}
