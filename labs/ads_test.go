package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestAPI(t *testing.T) {
	if _, err := NewAPI(""); err == nil {
		t.Fatal("empty token accepted")
	}
	const token = "test-only"
	handler, err := NewAPI(token)
	if err != nil {
		t.Fatal(err)
	}
	checkAPI(t, handler)
}

func checkAPI(t *testing.T, handler http.Handler) {
	const token = "test-only"
	server := httptest.NewServer(handler)
	defer server.Close()
	client := server.Client()
	client.Timeout = 3 * time.Second
	send := func(method, path, body, auth string, want int) string {
		t.Helper()
		r, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if auth != "" {
			r.Header.Set("Authorization", "Bearer "+auth)
		}
		resp, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want {
			t.Fatalf("%s %s got %d expected %d: %v", method, path, resp.StatusCode, want, err)
		}
		if want == 201 && resp.Header.Get("Location") != "/ads/1" {
			t.Fatal("missing resource location")
		}
		if want == 401 && resp.Header.Get("WWW-Authenticate") != "Bearer" {
			t.Fatal("missing authentication challenge")
		}
		return strings.TrimSpace(string(data))
	}
	const body = `{"title":"  Лампа ","price":0}`
	send("POST", "/ads", body, "", 401)
	send("POST", "/ads", body, "wrong", 401)
	send("POST", "/ads", "", token, 415)
	for _, bad := range []string{`{"price":10}`, `{"title":"Стул"}`, `{"title":" ","price":3}`, `{"title":"Стул","price":-1}`, `{"title":"Стул","price":1,"id":2}`, `{"title":"a\u0000b","price":3}`, body + body, body + strings.Repeat(" ", 4096)} {
		send("POST", "/ads", bad, token, 400)
	}
	if send("GET", "/ads", "", "", 200) != "[]" {
		t.Fatal("invalid request created an ad")
	}
	var ad Ad
	if json.Unmarshal([]byte(send("POST", "/ads", body, token, 201)), &ad) != nil || ad != (Ad{1, "Лампа", 0}) {
		t.Fatal("wrong created ad")
	}
	send("DELETE", "/ads/1", "", "wrong", 401)
	got := send("GET", "/ads/1", "", "", 200)
	if list := send("GET", "/ads", "", "", 200); list != "["+got+"]" {
		t.Fatal("list does not contain created ad")
	}
	send("DELETE", "/ads/1", "", token, 204)
	send("GET", "/ads/1", "", "", 404)
	send("DELETE", "/ads/1", "", token, 404)
	send("PUT", "/ads", "", "", 405)
}

func TestConcurrentWrites(t *testing.T) {
	api, err := NewAPI("token")
	if err != nil {
		t.Fatal(err)
	}
	checkConcurrent(t, api)
}

func checkConcurrent(t *testing.T, api http.Handler) {
	var group sync.WaitGroup
	for i := range 20 {
		group.Go(func() {
			req := httptest.NewRequest("POST", "/ads", strings.NewReader(fmt.Sprintf(`{"title":"Стол","price":%d}`, i)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer token")
			w := httptest.NewRecorder()
			api.ServeHTTP(w, req)
			if w.Code != 201 {
				t.Error(w.Code)
			}
		})
	}
	group.Wait()
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest("GET", "/ads", nil))
	var ads []Ad
	if json.Unmarshal(w.Body.Bytes(), &ads) != nil || len(ads) != 20 {
		t.Fatal("lost ads")
	}
	for i, ad := range ads {
		if ad.ID != i+1 {
			t.Fatal("duplicate id or unstable order")
		}
	}
}
