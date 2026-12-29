package covers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSameTitle(t *testing.T) {
	same := [][2]string{
		{"OK Computer", "OK Computer (Remastered 2017)"},
		{"Signals", "signals"},
		{"Given Up - Single", "Given Up"},
		{"Затмение", "затмение"},
		{"The Coliseum EP", "The Coliseum EP"},
		{"Battlecry", "Battlecry (Deluxe Edition)"},
	}
	for _, pair := range same {
		if !SameTitle(pair[0], pair[1]) {
			t.Errorf("%q and %q must match", pair[0], pair[1])
		}
	}

	different := [][2]string{
		{"Up", "Given Up"},
		{"Hybrid Theory", "Meteora"},
		{"", ""},
	}
	for _, pair := range different {
		if SameTitle(pair[0], pair[1]) {
			t.Errorf("%q and %q must not match", pair[0], pair[1])
		}
	}
}

func TestSameArtist(t *testing.T) {
	if !SameArtist("Tanri, LimE Music", "Tanri") || !SameArtist("Mental Discipline feat. Stassy Collins", "Mental Discipline") {
		t.Fatal("the first artist must be enough")
	}
	if !SameArtist("Ben Foster & Murray Gold", "Murray Gold") || !SameArtist("Sub-Urban Tribe", "Suburban Tribe") {
		t.Fatal("any common artist must be enough")
	}
	if SameArtist("Linkin Park", "Park") || SameArtist("X Ambassadors", "Ambassadors") {
		t.Fatal("different artists match")
	}
}

func testClient(handler http.HandlerFunc) (*Client, func()) {
	server := httptest.NewServer(handler)
	client := NewClient()
	client.CAAURL, client.ITunesURL, client.MusicBrainzURL = server.URL, server.URL, server.URL
	client.caa.every, client.itunes.every, client.musicbrainz.every = 0, 0, 0
	return client, server.Close
}

func TestCoverArtArchiveFallsBackToReleaseGroup(t *testing.T) {
	client, stop := testClient(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/release-group/abc/") {
			http.Redirect(w, r, "https://archive.org/x.jpg", http.StatusTemporaryRedirect)
			return
		}
		http.NotFound(w, r)
	})
	defer stop()

	address, err := client.FromCoverArtArchive(context.Background(), "abc")
	if err != nil || !strings.HasSuffix(address, "/release-group/abc/front-500") {
		t.Fatalf("got %q %v", address, err)
	}
}

func TestITunesChecksTheMatch(t *testing.T) {
	client, stop := testClient(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"results":[
			{"artistName":"Other","collectionName":"Signals","artworkUrl100":"https://a/wrong/100x100bb.jpg"},
			{"artistName":"Mallory Knox","collectionName":"Signals (Deluxe Edition)","artworkUrl100":"https://a/right/100x100bb.jpg"}
		]}`))
	})
	defer stop()

	address, err := client.FromITunes(context.Background(), "Mallory Knox", "Signals")
	if err != nil || address != "https://a/right/600x600bb.jpg" {
		t.Fatalf("got %q %v", address, err)
	}

	address, _ = client.FromITunes(context.Background(), "Mallory Knox", "Unknown Album")
	if address != "" {
		t.Fatalf("a wrong album is accepted: %q", address)
	}
}

func TestMusicBrainzRequiresScoreAndCover(t *testing.T) {
	client, stop := testClient(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/ws/2/release-group"):
			if !strings.Contains(r.URL.Query().Get("query"), `releasegroup:"Затмение"`) {
				t.Errorf("bad query %q", r.URL.Query().Get("query"))
			}
			w.Write([]byte(`{"release-groups":[
				{"id":"low","title":"Затмение","score":60,"artist-credit":[{"name":"Darker Than Dark"}]},
				{"id":"nocover","title":"Затмение","score":100,"artist-credit":[{"name":"Darker Than Dark"}]},
				{"id":"good","title":"Затмение","score":95,"artist-credit":[{"name":"Darker Than Dark"}]}
			]}`))
		case strings.HasPrefix(r.URL.Path, "/release-group/good/"):
			w.WriteHeader(http.StatusTemporaryRedirect)
		default:
			http.NotFound(w, r)
		}
	})
	defer stop()

	address, err := client.FromMusicBrainz(context.Background(), "Darker Than Dark", "Затмение")
	if err != nil || !strings.Contains(address, "/release-group/good/") {
		t.Fatalf("got %q %v", address, err)
	}
}

func TestLimitedAnswerPausesTheSource(t *testing.T) {
	client, stop := testClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	defer stop()

	_, err := client.FromITunes(context.Background(), "a", "b")
	if err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("got %v", err)
	}
	if time.Until(client.itunes.next) < 50*time.Second {
		t.Fatal("the source is not paused")
	}
}

func TestPausedMusicBrainzIsSkipped(t *testing.T) {
	client, stop := testClient(func(w http.ResponseWriter, r *http.Request) {
		t.Error("a paused source must not be asked")
	})
	defer stop()

	client.musicbrainz.pause(time.Minute)
	started := time.Now()
	if _, err := client.FromMusicBrainz(context.Background(), "a", "b"); err == nil || time.Since(started) > time.Second {
		t.Fatalf("got %v after %s", err, time.Since(started))
	}
}

func TestSimilarTitle(t *testing.T) {
	similar := [][2]string{
		{"Suburban Tribe", "Collections: Sub-Urban Tribe"},
		{"Torchwood - Original Television Soundtrack", "Torchwood (Original Television Soundtrack)"},
		{"Assassin's Creed 2", "Assassin's Creed II (Original Game Soundtrack)"},
	}
	for _, pair := range similar {
		if !SimilarTitle(pair[0], pair[1]) {
			t.Errorf("%q and %q must be similar", pair[0], pair[1])
		}
	}
	if SimilarTitle("Hybrid Theory", "Meteora") || SimilarTitle("Up", "Given Up Live") {
		t.Fatal("different albums are similar")
	}
}

func TestITunesSongsTakeTheAlbumOfTheTrack(t *testing.T) {
	client, stop := testClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("entity") != "song" {
			t.Errorf("entity %q", r.URL.Query().Get("entity"))
		}
		w.Write([]byte(`{"results":[
			{"artistName":"Mark Petrie","collectionName":"Soundtrack for an Action Movie","artworkUrl100":"https://a/action/100x100bb.jpg"}
		]}`))
	})
	defer stop()

	address, err := client.FromITunesSongs(context.Background(), "Mark Petrie", "Soundtrack for an Action Movie")
	if err != nil || address != "https://a/action/600x600bb.jpg" {
		t.Fatalf("got %q %v", address, err)
	}
}
