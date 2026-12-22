package openalex

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const baseURl = "https://api.openalex.org"

type Client struct {
	httpClient *http.Client
	baseURL    string
}

type SearchResponse struct {
	Results []Work `json:"results"`
	Meta    struct {
		Count   int `json:"count"`
		PerPage int `json:"per_page"`
		Page    int `json:"page"`
	} `json:"meta"`
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL: baseURl,
	}
}

func (c *Client) SearchWorks(
	ctx context.Context,
	query string,
	perPage int,
) (*SearchResponse, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("search query cannot be empty")
	}

	if perPage <= 0 || perPage > 100 {
		perPage = 10
	}

	params := url.Values{}
	params.Set("search", query)
	params.Set("per_page", fmt.Sprintf("%d", perPage))

	var result SearchResponse

	endpoint := c.baseURL + "/works?" + params.Encode()

	if err := c.get(
		ctx,
		endpoint,
		&result,
	); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) GetWork(
	ctx context.Context,
	workID string,
) (*Work, error) {
	workID = strings.TrimSpace(workID)
	workID = strings.TrimPrefix(workID, "http://openalex.org/")

	if workID == "" {
		return nil, fmt.Errorf("Work ID cannot be empty")
	}

	endpoint := c.baseURL + "/works/" + url.PathEscape(workID)

	var result Work

	if err := c.get(
		ctx,
		endpoint,
		&result,
	); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) GetCitingWorks(
	ctx context.Context,
	workID string,
	perPage int,
) (*SearchResponse, error) {
	workID = strings.TrimSpace(workID)
	workID = strings.TrimPrefix(workID, "https://openalex.org/")

	if workID == "" {
		return nil, fmt.Errorf("work ID cannot be empty")
	}

	if perPage <= 0 || perPage > 100 {
		perPage = 10
	}

	params := url.Values{}
	params.Set("filter", "cites:"+workID)
	params.Set("per_page", fmt.Sprintf("%d", perPage))
	params.Set("sort", "cited_by_count:desc")

	endpoint := c.baseURL + "/works?" + params.Encode()

	var result SearchResponse

	if err := c.get(ctx, endpoint, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) get(
	ctx context.Context,
	endpoint string,
	target any,
) error {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)

	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "OpenAlex-MCP/1.0")

	resp, err := c.httpClient.Do(req)

	if err != nil {
		return fmt.Errorf("OpenAlex request failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"OpenAlex returned HTTP status: %d",
			resp.StatusCode,
		)
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("decode OpenAlex response: %w", err)
	}

	return nil
}
