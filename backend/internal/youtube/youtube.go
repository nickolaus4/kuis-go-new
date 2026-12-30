// Package youtube menormalisasi masukan admin menjadi ID video YouTube.
package youtube

import (
	"errors"
	"net/url"
	"regexp"
	"strings"

	"mathsmp/backend/internal/httpx"
)

// ErrInvalidYouTube: masukan bukan ID atau URL video YouTube yang didukung.
var ErrInvalidYouTube = errors.New("youtube: link atau ID video tidak valid")

var idRe = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// Normalize mengembalikan ID video. Masukan kosong → ("", nil): kosongkan video.
func Normalize(input string) (string, error) {
	s := strings.TrimSpace(input)
	if s == "" || idRe.MatchString(s) {
		return s, nil
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", ErrInvalidYouTube
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	var id string
	switch strings.ToLower(u.Host) {
	case "youtu.be":
		if len(parts) == 1 {
			id = parts[0]
		}
	case "youtube.com", "www.youtube.com", "m.youtube.com", "youtube-nocookie.com", "www.youtube-nocookie.com":
		switch {
		case len(parts) == 1 && parts[0] == "watch":
			id = u.Query().Get("v")
		case len(parts) == 2 && (parts[0] == "embed" || parts[0] == "shorts" || parts[0] == "live" || parts[0] == "v"):
			id = parts[1]
		}
	}
	// videoseries & live_stream: embed playlist/channel yang kebetulan 11 karakter.
	if !idRe.MatchString(id) || id == "videoseries" || id == "live_stream" {
		return "", ErrInvalidYouTube
	}
	return id, nil
}

// Field menormalisasi satu field input untuk handler: nil berarti tanpa video,
// masukan tidak valid menjadi error 422 pada field tersebut.
func Field(field, input string) (*string, error) {
	id, err := Normalize(input)
	if err != nil {
		return nil, httpx.Validation(httpx.FieldError{Field: field, Message: "Link atau ID video YouTube tidak valid"})
	}
	if id == "" {
		return nil, nil
	}
	return &id, nil
}
