package form

import (
	"bytes"
	"html/template"
)

type SharePageData struct {
	Title       string
	Description string
	ImageURL    string
	Canonical   string
	RedirectURL string
	SiteName    string
}

var shareHTMLTemplate = template.Must(template.New("form_share").Parse(`<!doctype html>
<html lang="ca">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>{{.Title}} — {{.SiteName}}</title>
<meta property="og:type" content="website" />
<meta property="og:site_name" content="{{.SiteName}}" />
<meta property="og:title" content="{{.Title}}" />
<meta property="og:description" content="{{.Description}}" />
<meta property="og:url" content="{{.Canonical}}" />
{{- if .ImageURL}}
<meta property="og:image" content="{{.ImageURL}}" />
{{- end}}
<meta name="twitter:card" content="summary_large_image" />
<meta name="twitter:title" content="{{.Title}}" />
<meta name="twitter:description" content="{{.Description}}" />
{{- if .ImageURL}}
<meta name="twitter:image" content="{{.ImageURL}}" />
{{- end}}
<meta http-equiv="refresh" content="0;url={{.RedirectURL}}" />
</head>
<body>
<p><a href="{{.RedirectURL}}">{{.Title}}</a></p>
</body>
</html>
`))

// RenderShareHTML genera el document HTML amb meta tags Open Graph escapats de forma segura (anti-XSS).
func RenderShareHTML(data SharePageData) (string, error) {
	var buf bytes.Buffer
	if err := shareHTMLTemplate.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
