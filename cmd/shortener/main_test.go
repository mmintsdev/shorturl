package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"shorturl/internal/app"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestServer() *httptest.Server {
	h := app.NewServer()
	return httptest.NewServer(h)
}

func newNoRedirectClient() *http.Client {
	c := &http.Client{}
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return c
}

func TestCreate_Success_TextPlain(t *testing.T) {
	ts := newTestServer()
	defer ts.Close()

	body := "https://example.com/path?q=1"
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/", strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()

	respBody, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	short := strings.TrimSpace(string(respBody))

	assert.Equal(t, http.StatusCreated, res.StatusCode, "ожидался 201 Created")
	assert.Equal(t, "text/plain", res.Header.Get("Content-Type"))

	re := regexp.MustCompile(`^http://localhost:8080/[A-Za-z0-9_-]{8}$`)
	assert.Regexp(t, re, short, "формат короткого URL некорректен")
}

func TestCreate_Success_NoContentTypeHeader(t *testing.T) {
	ts := newTestServer()
	defer ts.Close()

	req, err := http.NewRequest(http.MethodPost, ts.URL+"/", strings.NewReader("https://golang.org"))
	require.NoError(t, err)

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusCreated, res.StatusCode)
	assert.Equal(t, "text/plain", res.Header.Get("Content-Type"))
}

func TestCreate_BadContentType(t *testing.T) {
	ts := newTestServer()
	defer ts.Close()

	req, err := http.NewRequest(http.MethodPost, ts.URL+"/", strings.NewReader(`{"url":"https://example.com"}`))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusBadRequest, res.StatusCode, "должно отклонять не text/plain")
}

func TestCreate_BadURL(t *testing.T) {
	ts := newTestServer()
	defer ts.Close()

	cases := []string{
		"",
		"   ",
		"ftp://example.ru",
		"://broken",
	}

	for _, tc := range cases {
		t.Run(tc, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, ts.URL+"/", strings.NewReader(tc))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "text/plain")

			res, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer res.Body.Close()

			assert.Equal(t, http.StatusBadRequest, res.StatusCode)
		})
	}
}

func TestRedirect_Success(t *testing.T) {
	ts := newTestServer()
	defer ts.Close()

	createReq, err := http.NewRequest(http.MethodPost, ts.URL+"/", strings.NewReader("https://www.youtube.com"))
	require.NoError(t, err)
	createReq.Header.Set("Content-Type", "text/plain")

	createRes, err := http.DefaultClient.Do(createReq)
	require.NoError(t, err)
	defer createRes.Body.Close()
	require.Equal(t, http.StatusCreated, createRes.StatusCode)

	body, err := io.ReadAll(createRes.Body)
	require.NoError(t, err)
	short := strings.TrimSpace(string(body))

	id := short[strings.LastIndex(short, "/")+1:]

	client := newNoRedirectClient()
	getRes, err := client.Get(ts.URL + "/" + id)
	require.NoError(t, err)
	defer getRes.Body.Close()

	assert.Equal(t, http.StatusTemporaryRedirect, getRes.StatusCode)
	assert.Equal(t, "https://www.youtube.com", getRes.Header.Get("Location"))
}

func TestRedirect_NotFoundOrBadPath(t *testing.T) {
	ts := newTestServer()
	defer ts.Close()

	client := newNoRedirectClient()

	t.Run("GET / -> 400", func(t *testing.T) {
		res, err := client.Get(ts.URL + "/")
		require.NoError(t, err)
		defer res.Body.Close()
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})

	t.Run("GET /unknown -> 400", func(t *testing.T) {
		res, err := client.Get(ts.URL + "/unknown-id")
		require.NoError(t, err)
		defer res.Body.Close()
		assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	})
}

func TestMethodNotAllowed(t *testing.T) {
	ts := newTestServer()
	defer ts.Close()

	req, err := http.NewRequest(http.MethodPut, ts.URL+"/", nil)
	require.NoError(t, err)

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}
