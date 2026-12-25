package scrobble_service

import (
	"testing"

	"openfm/src/repo/models"
)

func TestNormalizeKeepsOnlyHttpImages(t *testing.T) {
	cases := map[string]string{
		"https://avatars.yandex.net/get-music-content/1/2/400x400": "https://avatars.yandex.net/get-music-content/1/2/400x400",
		"//img.example.com/a.jpg":                                  "https://img.example.com/a.jpg",
		"javascript:alert(1)":                                      "",
		"avatars.yandex.net/x/%%":                                  "",
		"":                                                         "",
	}

	for input, expected := range cases {
		if got := Normalize(models.TrackInfo{ImageUrl: input}).ImageUrl; got != expected {
			t.Errorf("%q: got %q, want %q", input, got, expected)
		}
	}
}
