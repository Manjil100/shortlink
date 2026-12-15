package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	store, _ := OpenStore("")
	ts := httptest.NewServer(nil)
	ts.Config.Handler = (&Server{store: store, base: ts.URL}).Routes()
	t.Cleanup(ts.Close)
	return ts
}

func post(t *testing.T, ts *httptest.Server, body string) (*http.Response, map[string]any) {
	t.Helper()
	res, err := http.Post(ts.URL+"/api/links", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	json.NewDecoder(res.Body).Decode(&out)
	return res, out
}

func TestShortenRedirectAndCount(t *testing.T) {
	ts := newTestServer(t)
	res, link := post(t, ts, `{"url": "https://github.com/Manjil100", "code": "manjil"}`)
	if res.StatusCode != http.StatusCreated || link["short_url"] != ts.URL+"/manjil" {
		t.Fatalf("create: %d %v", res.StatusCode, link)
	}

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for i := 0; i < 3; i++ {
		r, err := client.Get(ts.URL + "/manjil")
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != http.StatusFound || r.Header.Get("Location") != "https://github.com/Manjil100" {
			t.Fatalf("redirect: %d %s", r.StatusCode, r.Header.Get("Location"))
		}
	}

	r, _ := http.Get(ts.URL + "/api/links/manjil")
	var stats map[string]any
	json.NewDecoder(r.Body).Decode(&stats)
	r.Body.Close()
	if stats["clicks"] != float64(3) {
		t.Fatalf("clicks = %v", stats["clicks"])
	}
}

func TestErrorsComeBackAsJSON(t *testing.T) {
	ts := newTestServer(t)
	cases := []struct {
		body   string
		status int
	}{
		{`not json`, http.StatusBadRequest},
		{`{"url": "example.com"}`, http.StatusBadRequest},
		{`{"url": "https://example.com", "code": "x"}`, http.StatusBadRequest},
	}
	for _, c := range cases {
		res, out := post(t, ts, c.body)
		if res.StatusCode != c.status || out["error"] == "" || out["error"] == nil {
			t.Errorf("%s: got %d %v", c.body, res.StatusCode, out)
		}
	}
	post(t, ts, `{"url": "https://example.com", "code": "taken"}`)
	if res, _ := post(t, ts, `{"url": "https://other.example", "code": "taken"}`); res.StatusCode != http.StatusConflict {
		t.Errorf("duplicate code: %d", res.StatusCode)
	}
	if r, _ := http.Get(ts.URL + "/nope"); r.StatusCode != http.StatusNotFound {
		t.Errorf("unknown code: %d", r.StatusCode)
	}
}

func TestDeleteAndList(t *testing.T) {
	ts := newTestServer(t)
	post(t, ts, `{"url": "https://a.example", "code": "one"}`)
	post(t, ts, `{"url": "https://b.example", "code": "two"}`)

	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/api/links/one", nil)
	if r, _ := http.DefaultClient.Do(req); r.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: %d", r.StatusCode)
	}
	r, _ := http.Get(ts.URL + "/api/links")
	var list []map[string]any
	json.NewDecoder(r.Body).Decode(&list)
	if len(list) != 1 || list[0]["code"] != "two" {
		t.Fatalf("list = %v", list)
	}
}
