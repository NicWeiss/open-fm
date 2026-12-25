package scrobbler

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestXmlFollowsLastfmConventions(t *testing.T) {
	var buffer bytes.Buffer
	writeXml(&buffer, "scrobbles", O{
		{"scrobble", O{
			{"artist", O{{"corrected", "0"}, {"#text", "Björk & Co"}}},
			{"timestamp", "123"},
		}},
		{"@attr", O{{"accepted", 1}, {"ignored", 0}}},
	})

	expected := `<scrobbles accepted="1" ignored="0"><scrobble><artist corrected="0">Björk &amp; Co</artist><timestamp>123</timestamp></scrobble></scrobbles>`
	if buffer.String() != expected {
		t.Fatalf("got\n%s\nwant\n%s", buffer.String(), expected)
	}
}

func TestXmlRepeatsListItems(t *testing.T) {
	var buffer bytes.Buffer
	writeXml(&buffer, "recenttracks", O{
		{"track", []O{{{"@attr", O{{"nowplaying", "true"}}}, {"name", "a"}}, {{"name", "b"}}}},
	})

	expected := `<recenttracks><track nowplaying="true"><name>a</name></track><track><name>b</name></track></recenttracks>`
	if buffer.String() != expected {
		t.Fatalf("got %s", buffer.String())
	}
}

func TestJsonKeepsOrder(t *testing.T) {
	body, err := json.Marshal(O{{"b", 1}, {"a", O{{"#text", "x"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{"b":1,"a":{"#text":"x"}}` {
		t.Fatalf("got %s", body)
	}
}

func TestIndexes(t *testing.T) {
	form := map[string][]string{"artist[10]": {"x"}, "artist[2]": {"y"}, "artist": {"z"}, "artist[x]": {"w"}, "track[0]": {"t"}}
	got := indexes(form, "artist")
	if len(got) != 2 || got[0] != 2 || got[1] != 10 {
		t.Fatalf("got %v", got)
	}
}
