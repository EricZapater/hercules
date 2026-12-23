package academy

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	youtubeIDRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)
	vimeoIDRe   = regexp.MustCompile(`^[0-9]{4,15}$`)
	mdSyntaxRe  = regexp.MustCompile(`(?m)^#{1,6}\s+|[*_~` + "`" + `>\[\]()]+`)
	mdLinkRe    = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	spaceRe     = regexp.MustCompile(`\s+`)
)

// ParseExternalVideoURL valida estrictament URLs de YouTube o Vimeo i deriva la URL d'embed segura.
func ParseExternalVideoURL(raw string) (source, normalizedExternalURL, embedURL string, err error) {
	trimmed := strings.TrimSpace(raw)
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" {
		return "", "", "", validationErr("Invalid video URL", map[string]string{"url": "Only valid YouTube or Vimeo http/https URLs are allowed"})
	}
	host := strings.ToLower(u.Hostname())

	switch host {
	case "youtu.be":
		id := strings.Trim(u.Path, "/")
		if !youtubeIDRe.MatchString(id) {
			return "", "", "", validationErr("Invalid YouTube video ID", map[string]string{"url": "Could not extract a valid YouTube video ID"})
		}
		return VideoSourceYouTube, "https://www.youtube.com/watch?v=" + id, "https://www.youtube-nocookie.com/embed/" + id, nil

	case "youtube.com", "www.youtube.com", "m.youtube.com", "youtube-nocookie.com", "www.youtube-nocookie.com":
		var id string
		switch {
		case u.Path == "/watch":
			id = u.Query().Get("v")
		case strings.HasPrefix(u.Path, "/embed/"):
			id = strings.TrimPrefix(u.Path, "/embed/")
			id = strings.Split(id, "/")[0]
		case strings.HasPrefix(u.Path, "/shorts/"):
			id = strings.TrimPrefix(u.Path, "/shorts/")
			id = strings.Split(id, "/")[0]
		case strings.HasPrefix(u.Path, "/live/"):
			id = strings.TrimPrefix(u.Path, "/live/")
			id = strings.Split(id, "/")[0]
		}
		if !youtubeIDRe.MatchString(id) {
			return "", "", "", validationErr("Invalid YouTube video URL", map[string]string{"url": "Could not extract a valid YouTube video ID"})
		}
		return VideoSourceYouTube, "https://www.youtube.com/watch?v=" + id, "https://www.youtube-nocookie.com/embed/" + id, nil

	case "vimeo.com", "www.vimeo.com", "player.vimeo.com":
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		var id string
		if host == "player.vimeo.com" && len(parts) >= 2 && parts[0] == "video" {
			id = parts[1]
		} else if len(parts) >= 1 {
			id = parts[len(parts)-1]
		}
		if !vimeoIDRe.MatchString(id) {
			return "", "", "", validationErr("Invalid Vimeo video URL", map[string]string{"url": "Could not extract a valid Vimeo video ID"})
		}
		return VideoSourceVimeo, "https://vimeo.com/" + id, "https://player.vimeo.com/video/" + id, nil
	}

	return "", "", "", validationErr("Unsupported video provider", map[string]string{"url": "Only YouTube and Vimeo URLs are supported"})
}

// NormalizeTags normalitza tags en minúscules, sense `#` inicial i sense duplicats.
func NormalizeTags(tags []string) ([]string, error) {
	if len(tags) > 20 {
		return nil, validationErr("Too many tags", map[string]string{"tags": "Maximum 20 tags allowed"})
	}
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.ToLower(strings.TrimSpace(raw))
		tag = strings.TrimLeft(tag, "#")
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if len([]rune(tag)) > 50 {
			return nil, validationErr("Tag too long", map[string]string{"tags": fmt.Sprintf("Tag %q exceeds 50 characters", tag)})
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		out = append(out, tag)
	}
	return out, nil
}

// ExtractExcerpt converteix un text Markdown en un resum pla curt per a targetes del catàleg.
func ExtractExcerpt(markdown string, maxLen int) string {
	s := mdLinkRe.ReplaceAllString(markdown, "$1")
	s = mdSyntaxRe.ReplaceAllString(s, " ")
	s = spaceRe.ReplaceAllString(strings.TrimSpace(s), " ")
	if maxLen <= 0 || len([]rune(s)) <= maxLen {
		return s
	}
	runes := []rune(s)
	return strings.TrimSpace(string(runes[:maxLen])) + "…"
}
