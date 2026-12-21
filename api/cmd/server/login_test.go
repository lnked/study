package main

import "testing"

func TestLocalOrigin(t *testing.T) {
	for _, s := range []string{"http://127.0.0.1:5191", "https://localhost", "http://[::1]:8080"} {
		if !localOrigin(s) {
			t.Error(s)
		}
	}
	for _, s := range []string{"https://learn.example.org", "https://localhost.example.org", "http://localhost/", "https://user@localhost", "http://localhost?q=1", "file://localhost", ""} {
		if localOrigin(s) {
			t.Error(s)
		}
	}
}
