package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/course"
)

func TestCookie(t *testing.T) {
	login := Login{}
	c := login.cookie("token")
	if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Domain != "" || c.Name != "__Host-study" || c.MaxAge <= 0 {
		t.Fatal("unsafe session cookie")
	}
	if login.cookie("").MaxAge != -1 {
		t.Fatal("missing deletion")
	}
	login.Dev = true
	if login.cookie("token").Secure || login.cookie("token").Name == c.Name {
		t.Fatal("invalid local cookie")
	}
}

func TestGuest(t *testing.T) {
	const origin = "http://127.0.0.1:5191"
	const json = "application/json"
	mux := New(course.Catalog(), Login{Origin: origin})
	for _, tc := range []struct {
		path, origin, media, body string
		status                    int
	}{
		{"code", origin, json, "{}", 503},
		{"verify", origin, json, "{}", 503},
		{"code", "", json, "{}", 403},
		{"verify", "https://example.test", json, "{}", 403},
		{"logout", origin, "text/plain", "{}", 415},
		{"logout", origin, json, "{}{}", 400},
		{"logout", origin, json, "{}", 204},
		{"session", "", "", "", 401},
	} {
		method := "POST"
		if tc.path == "session" {
			method = "GET"
		}
		r := httptest.NewRequest(method, "/api/v1/auth/"+tc.path, strings.NewReader(tc.body))
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Content-Type", tc.media)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s got %d want %d", tc.path, w.Code, tc.status)
		}
	}

	t.Run("cannot revoke session without database", func(t *testing.T) {
		for _, dev := range []bool{false, true} {
			mux := New(course.Catalog(), Login{Origin: origin, Dev: dev})
			for _, cookieDev := range []bool{false, true} {
				r := httptest.NewRequest("POST", "/api/v1/auth/logout", strings.NewReader("{}"))
				r.Header.Set("Origin", origin)
				r.Header.Set("Content-Type", json)
				r.AddCookie(Login{Dev: cookieDev}.cookie("token"))
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, r)
				if w.Code != http.StatusServiceUnavailable || len(w.Header().Values("Set-Cookie")) != 0 {
					t.Errorf("logout must preserve cookie when revocation is unavailable (dev=%t, cookieDev=%t)", dev, cookieDev)
				}
			}
		}
	})
}
