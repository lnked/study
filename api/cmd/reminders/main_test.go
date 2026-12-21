package main

import (
	"mime"
	"strings"
	"testing"
)

func TestReminderTranslations(t *testing.T) {
	seen := map[string]bool{}
	for _, lang := range []string{"ru", "en", "es", "pt-BR", "de", "fr", "zh-CN"} {
		m := templates[lang]
		h, b, ok := strings.Cut(m.message(), "\r\n\r\n")
		_, sub, _ := strings.Cut(h, "Subject: ")
		sub, _, _ = strings.Cut(sub, "\r\n")
		decoded, err := new(mime.WordDecoder).DecodeHeader(sub)
		if err != nil || decoded == "" || decoded != m.subject || !ok || b != m.body+"\r\n" || !strings.Contains(b, "study") || seen[b] {
			t.Errorf("incomplete template: %s", lang)
		}
		seen[b] = true
	}
}
