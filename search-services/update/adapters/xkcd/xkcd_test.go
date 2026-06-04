package xkcd

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/exerayy/xkcd-comics-search/search-services/update/core"
)

const urlXKCD = "https://xkcd.com"

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{
			name:    "empty url returns error",
			url:     "",
			wantErr: true,
		},
		{
			name:    "valid url creates client",
			url:     urlXKCD,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.url, time.Second, discardLogger())
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, client)
				assert.Contains(t, err.Error(), "empty base url specified")
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
				assert.Equal(t, tt.url, client.url)
			}
		})
	}
}

func TestFetchComic_Success(t *testing.T) {
	expectedResponse := xkcdResponse{
		Num:        1,
		Title:      "Test Comic",
		Alt:        "Test Alt",
		Img:        urlXKCD + "/comics/test.png",
		Transcript: "Test transcript",
		SafeTitle:  "Test Comic",
		Day:        "1",
		Month:      "1",
		Year:       "2026",
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/1/"+infoJSONEndpoint, r.URL.Path)
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(expectedResponse)
		assert.NoError(t, err)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	resp, err := client.fetchComic(context.Background(), "1/"+infoJSONEndpoint)
	assert.NoError(t, err)
	assert.Equal(t, expectedResponse, resp)
}

func TestFetchComic_RequestCreationError(t *testing.T) {
	client := &Client{
		url:    "://invalid-url",
		client: http.Client{Timeout: time.Second},
		log:    discardLogger(),
	}

	_, err := client.fetchComic(context.Background(), "test")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create request")
}

func TestFetchComic_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	_, err = client.fetchComic(context.Background(), "test")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected status code: 500")
}

func TestFetchComic_NotFound_HttpError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	_, err = client.fetchComic(context.Background(), "test")
	assert.Error(t, err)
	assert.True(t, errors.Is(err, core.ErrNotFound))
	assert.Contains(t, err.Error(), "comic not found")
}

func TestFetchComic_ReadError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("short"))
		assert.NoError(t, err)
		hj, ok := w.(http.Hijacker)
		if ok {
			conn, _, err := hj.Hijack()
			if err == nil {
				closeErr := conn.Close()
				assert.NoError(t, closeErr)
			}
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	_, err = client.fetchComic(context.Background(), "test")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read response body")
}

func TestFetchComic_JSONError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("invalid json"))
		assert.NoError(t, err)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	_, err = client.fetchComic(context.Background(), "test")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse JSON response")
}

func TestFetchComic_CloseBodyError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(xkcdResponse{
			Num:   1,
			Day:   "1",
			Month: "1",
			Year:  "2026",
		})
		assert.NoError(t, err)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	_, err = client.fetchComic(context.Background(), "1/"+infoJSONEndpoint)
	assert.NoError(t, err)
}

func TestGet_Success(t *testing.T) {
	xkcdResp := xkcdResponse{
		Num:        1,
		Title:      "Test Comic",
		Alt:        "Test Alt",
		Img:        urlXKCD + "/comics/test.png",
		Transcript: "Test transcript",
		SafeTitle:  "Test Comic",
		Day:        "1",
		Month:      "1",
		Year:       "2026",
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(xkcdResp)
		assert.NoError(t, err)
	}))
	defer server.Close()

	expectedInfo := core.XKCDInfo{
		ID:         1,
		URL:        server.URL + "/1",
		Title:      "Test Comic",
		ImageURL:   urlXKCD + "/comics/test.png",
		Alt:        "Test Alt",
		SafeTitle:  "Test Comic",
		Transcript: "Test transcript",
		Date:       parseDateHelper("2026-1-1"),
	}

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	info, err := client.Get(context.Background(), 1)
	assert.NoError(t, err)
	assert.Equal(t, expectedInfo, info)
}

func TestGet_FetchError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	_, err = client.Get(context.Background(), 1)
	assert.Error(t, err)
}

func TestLastID_Success(t *testing.T) {
	xkcdResp := xkcdResponse{
		Num:   10,
		Day:   "1",
		Month: "1",
		Year:  "2026",
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/"+infoJSONEndpoint, r.URL.Path)
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(xkcdResp)
		assert.NoError(t, err)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	id, err := client.LastID(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 10, id)
}

func TestLastID_FetchError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, time.Second, discardLogger())
	assert.NoError(t, err)

	_, err = client.LastID(context.Background())
	assert.Error(t, err)
}

func TestGetDateFromXKCD_Success(t *testing.T) {
	client := &Client{
		log: discardLogger(),
	}

	xkcdResp := xkcdResponse{
		Year:  "2026",
		Month: "12",
		Day:   "25",
	}

	date := client.getDateFromXKCD(xkcdResp)
	assert.NotNil(t, date)
	assert.Equal(t, 2026, date.Year())
	assert.Equal(t, time.December, date.Month())
	assert.Equal(t, 25, date.Day())
}

func TestGetDateFromXKCD_InvalidDate(t *testing.T) {
	logger := discardLogger()
	client := &Client{
		log: logger,
	}

	xkcdResp := xkcdResponse{
		Year:  "invalid",
		Month: "invalid",
		Day:   "invalid",
	}

	date := client.getDateFromXKCD(xkcdResp)
	assert.Nil(t, date)
}

func parseDateHelper(dateStr string) *time.Time {
	date, err := time.Parse(dateLayout, dateStr)
	if err != nil {
		return nil
	}
	return &date
}
