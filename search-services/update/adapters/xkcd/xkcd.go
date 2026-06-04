package xkcd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/exerayy/xkcd-comics-search/search-services/update/core"
)

const (
	infoJSONEndpoint = "info.0.json"
	dateLayout       = "2006-1-2"
)

type Client struct {
	log    *slog.Logger
	client http.Client
	url    string
}

type xkcdResponse struct {
	Num        int    `json:"num"`
	Title      string `json:"title"`
	Alt        string `json:"alt"`
	Img        string `json:"img"`
	Transcript string `json:"transcript"`
	SafeTitle  string `json:"safe_title"`
	Day        string `json:"day"`
	Month      string `json:"month"`
	Year       string `json:"year"`
}

func NewClient(url string, timeout time.Duration, log *slog.Logger) (*Client, error) {
	if url == "" {
		return nil, fmt.Errorf("empty base url specified")
	}
	return &Client{
		client: http.Client{Timeout: timeout},
		log:    log,
		url:    url,
	}, nil
}

func (c Client) fetchComic(ctx context.Context, path string) (xkcdResponse, error) {
	requestURL := fmt.Sprintf("%s/%s", c.url, path)

	c.log.Debug("Fetching comic", "url", requestURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return xkcdResponse{}, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return xkcdResponse{}, fmt.Errorf("failed to execute request: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			c.log.Error("Failed to close response body", "error", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return xkcdResponse{}, fmt.Errorf("comic not found: status %d: %w", resp.StatusCode, core.ErrNotFound)
		}
		return xkcdResponse{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return xkcdResponse{}, fmt.Errorf("failed to read response body: %w", err)
	}

	var xkcdResp xkcdResponse
	if err = json.Unmarshal(body, &xkcdResp); err != nil {
		return xkcdResponse{}, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return xkcdResp, nil
}

func (c Client) Get(ctx context.Context, id int) (core.XKCDInfo, error) {
	path := fmt.Sprintf("%d/%s", id, infoJSONEndpoint)

	xkcdResp, err := c.fetchComic(ctx, path)
	if err != nil {
		return core.XKCDInfo{}, err
	}

	return core.XKCDInfo{
		ID:         xkcdResp.Num,
		URL:        fmt.Sprintf("%s/%d", c.url, xkcdResp.Num),
		Title:      xkcdResp.Title,
		ImageURL:   xkcdResp.Img,
		Alt:        xkcdResp.Alt,
		SafeTitle:  xkcdResp.SafeTitle,
		Transcript: xkcdResp.Transcript,
		Date:       c.getDateFromXKCD(xkcdResp),
	}, nil
}

func (c Client) getDateFromXKCD(info xkcdResponse) *time.Time {
	dateStr := fmt.Sprintf("%s-%s-%s", info.Year, info.Month, info.Day)
	date, err := time.Parse(dateLayout, dateStr)
	if err != nil {
		c.log.Error("failed to parse comic date", "error", err, "date", dateStr)
		return nil
	}

	return &date
}

func (c Client) LastID(ctx context.Context) (int, error) {
	xkcdResp, err := c.fetchComic(ctx, infoJSONEndpoint)
	if err != nil {
		return 0, err
	}

	return xkcdResp.Num, nil
}
