package mailer

import (
	"strings"
	"testing"
)

func TestBuildAvailabilityEmailLanguagesAndEscaping(t *testing.T) {
	cases := []struct {
		lang     string
		reminder bool
		wantSubj string
	}{
		{"ca", false, "La teva setmana ha estat planificada"},
		{"ca", true, "Recordatori: omple la teva disponibilitat"},
		{"es", false, "Tu semana ha sido planificada"},
		{"es", true, "Recordatorio: rellena tu disponibilidad"},
		{"en", false, "Your week has been planned"},
		{"en", true, "Reminder: fill in your availability"},
		{"fr", true, "Recordatori: omple la teva disponibilitat"}, // fallback to ca
	}

	for _, tc := range cases {
		subj, body := buildAvailabilityEmail(tc.reminder, "<Laia>", tc.lang, "2027-01-04", "https://example.com/availability")
		if subj != tc.wantSubj {
			t.Fatalf("lang=%s reminder=%v: got subj %q, want %q", tc.lang, tc.reminder, subj, tc.wantSubj)
		}
		if strings.Contains(body, "<Laia>") || !strings.Contains(body, "&lt;Laia&gt;") {
			t.Fatalf("expected HTML-escaped name in body, got %q", body)
		}
		if !strings.Contains(body, "2027-01-04") || !strings.Contains(body, "https://example.com/availability") {
			t.Fatalf("missing weekStart or url in body: %q", body)
		}
	}
}
