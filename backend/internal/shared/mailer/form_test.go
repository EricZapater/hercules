package mailer

import (
	"strings"
	"testing"
)

func TestBuildFormResponseEmailMultilangAndEscaping(t *testing.T) {
	tests := []struct {
		lang        string
		wantSubjSub string
		wantBodySub string
	}{
		{"ca", "Nova resposta", "S'ha rebut una nova resposta"},
		{"es", "Nueva respuesta", "Se ha recibido una nueva respuesta"},
		{"en", "New response", "A new response has been submitted"},
		{"fr", "Nova resposta", "S'ha rebut una nova resposta"},
	}

	for _, tc := range tests {
		subj, body := buildFormResponseEmail(
			"Marc <script>",
			tc.lang,
			"Inscripció & Trail",
			`Pol "Admin"`,
			"pol@example.com",
			"https://app.example.com/forms/1/responses",
		)
		if !strings.Contains(subj, tc.wantSubjSub) {
			t.Fatalf("lang=%s unexpected subject: %q", tc.lang, subj)
		}
		if !strings.Contains(body, tc.wantBodySub) {
			t.Fatalf("lang=%s unexpected body: %q", tc.lang, body)
		}
		if strings.Contains(body, "<script>") {
			t.Fatalf("lang=%s expected HTML escaping, got: %q", tc.lang, body)
		}
		if !strings.Contains(body, "&lt;script&gt;") || !strings.Contains(body, "Inscripció &amp; Trail") {
			t.Fatalf("lang=%s expected escaped values, got: %q", tc.lang, body)
		}
	}
}
