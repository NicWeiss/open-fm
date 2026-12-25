package import_service

import (
	"testing"
	"time"
)

func TestParseLastfmToCsv(t *testing.T) {
	scrobbles, skipped, err := ParseFile([]byte("\"Radiohead\",\"OK Computer\",\"Airbag\",\"31 Jan 2021 12:34\"\nbad,line,only\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(scrobbles) != 1 || skipped != 1 {
		t.Fatalf("got %d scrobbles, %d skipped", len(scrobbles), skipped)
	}

	s := scrobbles[0]
	if s.Info.Artist != "Radiohead" || s.Info.Album != "OK Computer" || s.Info.Track != "Airbag" {
		t.Fatalf("bad info %+v", s.Info)
	}
	if !s.PlayedAt.Equal(time.Date(2021, 1, 31, 12, 34, 0, 0, time.UTC)) {
		t.Fatalf("bad time %v", s.PlayedAt)
	}
}

func TestParseCsvWithHeader(t *testing.T) {
	data := "uts;utc_time;artist;artist_mbid;album;album_mbid;track;track_mbid\n1600000000;x;Moby;;Play;;Porcelain;m1\n"
	scrobbles, _, err := ParseFile([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(scrobbles) != 1 || scrobbles[0].Info.Track != "Porcelain" || scrobbles[0].Info.TrackMbid != "m1" ||
		scrobbles[0].PlayedAt.Unix() != 1600000000 {
		t.Fatalf("got %+v", scrobbles)
	}
}

func TestParseJsonPages(t *testing.T) {
	data := `[{"track":[
		{"artist":{"#text":"Moby","mbid":""},"name":"Porcelain","album":{"#text":"Play"},"date":{"uts":"1600000000"},
		 "image":[{"size":"small","#text":"s.jpg"},{"size":"extralarge","#text":"xl.jpg"}]},
		{"artist":{"#text":"Moby"},"name":"Now","@attr":{"nowplaying":"true"}}
	]},{"recenttracks":{"track":{"artist":"Moby","name":"Honey","date":{"uts":"1600000100"}}}}]`

	scrobbles, skipped, err := ParseFile([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(scrobbles) != 2 || skipped != 0 {
		t.Fatalf("got %d scrobbles, %d skipped", len(scrobbles), skipped)
	}
	if scrobbles[0].Info.ImageUrl != "xl.jpg" || scrobbles[1].Info.Track != "Honey" || scrobbles[1].Info.Artist != "Moby" {
		t.Fatalf("got %+v", scrobbles)
	}
}
