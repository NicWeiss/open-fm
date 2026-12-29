// Package cover_service fills the covers of the albums in the background:
// Cover Art Archive (by the MusicBrainz id), then iTunes, then MusicBrainz.
package cover_service

import (
	"context"
	"errors"
	"log"
	"time"

	"openfm/src/core"
	"openfm/src/integrations/covers"
	"openfm/src/repo/crud"
)

const (
	batchSize = 20
	// an album without a cover is searched again after this time
	recheckAfter = 30 * 24 * time.Hour
)

var client = covers.NewClient()

type source struct {
	name string
	// an optional source does not stop the queue when it is not available
	// (MusicBrainz is often busy): the album is checked again in a month
	optional bool
	find     func(ctx context.Context, album crud.AlbumToCover) (string, error)
}

// The strict sources go first; when they find nothing, the relaxed ones
// (other queries and the soft comparison of the names) are asked.
var sources = []source{
	{"coverartarchive", false, func(ctx context.Context, album crud.AlbumToCover) (string, error) {
		return client.FromCoverArtArchive(ctx, album.Mbid)
	}},
	{"itunes", false, func(ctx context.Context, album crud.AlbumToCover) (string, error) {
		return client.FromITunes(ctx, album.Artist, album.Title)
	}},
	{"musicbrainz", true, func(ctx context.Context, album crud.AlbumToCover) (string, error) {
		return client.FromMusicBrainz(ctx, album.Artist, album.Title)
	}},

	// relaxed pass
	{"itunes-songs", false, func(ctx context.Context, album crud.AlbumToCover) (string, error) {
		return client.FromITunesSongs(ctx, album.Artist, album.Title)
	}},
	{"itunes-artist", false, func(ctx context.Context, album crud.AlbumToCover) (string, error) {
		return client.FromITunesArtist(ctx, album.Artist, album.Title)
	}},
	{"musicbrainz-relaxed", true, func(ctx context.Context, album crud.AlbumToCover) (string, error) {
		return client.FromMusicBrainzRelaxed(ctx, album.Artist, album.Title)
	}},
}

// find returns the cover and its source. complete is false when a source
// has not answered: the album must be searched again soon.
func find(ctx context.Context, album crud.AlbumToCover) (string, string, bool) {
	complete := true

	for _, s := range sources {
		address, err := s.find(ctx, album)
		if address != "" {
			return address, s.name, true
		}
		if err != nil {
			if ctx.Err() == nil && !errors.Is(err, covers.ErrLimited) {
				log.Printf("Covers: %s, %q - %q: %v", s.name, album.Artist, album.Title, err)
			}
			if !s.optional {
				complete = false
			}
		}
	}

	return "", "", complete
}

// RunBatch processes a batch of the albums; it returns how many were handled.
func RunBatch(ctx context.Context) (int, error) {
	albums, err := crud.GetAlbumsWithoutCover(core.DB, time.Now().Add(-recheckAfter), batchSize)
	if err != nil {
		return 0, err
	}

	handled := 0
	for _, album := range albums {
		address, name, complete := find(ctx, album)
		if ctx.Err() != nil {
			return handled, nil
		}

		switch {
		case address != "":
			err = crud.SetAlbumCover(core.DB, album.Id, address, name, time.Now())
		case complete:
			err = crud.MarkCoverChecked(core.DB, album.Id, time.Now())
		default:
			// a source is not available: stop the batch, the task repeats it later
			return handled, nil
		}
		if err != nil {
			return handled, err
		}

		handled++
	}

	return handled, nil
}

func Stats() (crud.CoverStats, error) {
	return crud.GetCoverStats(core.DB)
}
