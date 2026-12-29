// Package import_service imports the listening history from last.fm (by the
// API in the background) or from an exported file.
package import_service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"openfm/src/core"
	"openfm/src/integrations/lastfm"
	"openfm/src/repo/crud"
	"openfm/src/repo/models"
	"openfm/src/services/apperr"
	"openfm/src/services/scrobble_service"
)

const (
	KindLastfm = "lastfm"
	KindFile   = "file"

	pageSize  = 200 // the maximum of user.getRecentTracks
	pageDelay = 250 * time.Millisecond
	batchSize = 500

	MaxFileSize = 64 << 20
)

var retryDelays = []time.Duration{2 * time.Second, 10 * time.Second, 30 * time.Second, time.Minute}

type LastfmParams struct {
	LastfmUser string
	ApiKey     string
	ApiUrl     string
	OnlyNew    bool
}

func ensureNoActiveImport(user models.User) error {
	active, err := crud.HasActiveImport(core.DB, user.Id)
	if err != nil {
		return err
	}
	if active {
		return apperr.Invalid("Another import is in progress")
	}

	return nil
}

// StartLastfm queues the import of the history of a last.fm user.
func StartLastfm(user models.User, params LastfmParams) (models.ImportJob, error) {
	params.LastfmUser = strings.TrimSpace(params.LastfmUser)
	params.ApiKey = strings.TrimSpace(params.ApiKey)
	params.ApiUrl = strings.TrimSpace(params.ApiUrl)

	if params.LastfmUser == "" {
		return models.ImportJob{}, apperr.Invalid("last.fm user is required")
	}
	if params.ApiKey == "" {
		params.ApiKey = core.Cfg.LastfmApiKey
	}
	if params.ApiKey == "" {
		return models.ImportJob{}, apperr.Invalid("last.fm API key is required")
	}
	if params.ApiUrl != "" {
		parsed, err := url.Parse(params.ApiUrl)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return models.ImportJob{}, apperr.Invalid("Bad API url")
		}
	}

	if err := ensureNoActiveImport(user); err != nil {
		return models.ImportJob{}, err
	}

	job := models.ImportJob{
		UserId:     user.Id,
		Kind:       KindLastfm,
		Status:     models.ImportPending,
		LastfmUser: params.LastfmUser,
		ApiKey:     params.ApiKey,
		ApiUrl:     params.ApiUrl,
	}

	if params.OnlyNew {
		last, err := crud.LastScrobbleTime(core.DB, user.Id)
		if err != nil {
			return models.ImportJob{}, err
		}
		if last != nil {
			from := last.Unix() + 1
			job.FromTs = &from
		}
	}

	job, err := crud.CreateImportJob(core.DB, job)
	if err == nil {
		Wake()
	}
	return job, err
}

func List(user models.User) ([]models.ImportJob, error) {
	return crud.GetImportJobs(core.DB, user.Id, 20)
}

func Cancel(user models.User, id int) error {
	found, err := crud.CancelImportJob(core.DB, id, user.Id, time.Now())
	if err != nil {
		return err
	}
	if !found {
		return apperr.NotFound("Active import not found")
	}

	return nil
}

// storeBatch writes the plays in one transaction. Already stored plays and
// the bad ones are counted as skipped.
func storeBatch(resolver *scrobble_service.Resolver, userId int, scrobbles []scrobble_service.Scrobble, source string) (int, int, error) {
	imported, skipped := 0, 0
	now := time.Now()

	err := core.InTx(func(tx *sql.Tx) error {
		resolver.Use(tx)
		imported, skipped = 0, 0

		for _, scrobble := range scrobbles {
			info := scrobble_service.Normalize(scrobble.Info)
			if scrobble_service.Validate(info, scrobble.PlayedAt, now) != scrobble_service.IgnoredNone {
				skipped++
				continue
			}

			trackId, albumId, err := resolver.Resolve(info)
			if err != nil {
				return err
			}

			created, err := crud.CreateScrobble(tx, userId, trackId, albumId, scrobble.PlayedAt, info.Duration, source)
			if err != nil {
				return err
			}
			if created {
				imported++
			} else {
				skipped++
			}
		}

		return nil
	})

	return imported, skipped, err
}

// storeLovedBatch restores the likes: the time of a line is the time of the like.
func storeLovedBatch(resolver *scrobble_service.Resolver, userId int, items []scrobble_service.Scrobble) (int, int, error) {
	imported, skipped := 0, 0

	err := core.InTx(func(tx *sql.Tx) error {
		resolver.Use(tx)
		imported, skipped = 0, 0

		for _, item := range items {
			info := scrobble_service.Normalize(item.Info)
			if info.Artist == "" || info.Track == "" {
				skipped++
				continue
			}

			trackId, _, err := resolver.Resolve(info)
			if err != nil {
				return err
			}

			created, err := crud.SetLovedAt(tx, userId, trackId, item.PlayedAt)
			if err != nil {
				return err
			}
			if created {
				imported++
			} else {
				skipped++
			}
		}

		return nil
	})

	return imported, skipped, err
}

// ImportFile parses the file and stores its plays (or likes) in the background.
func ImportFile(user models.User, name string, data []byte, target string) (models.ImportJob, error) {
	if target != models.ImportLoved {
		target = models.ImportScrobbles
	}

	if err := ensureNoActiveImport(user); err != nil {
		return models.ImportJob{}, err
	}

	scrobbles, skipped, err := ParseFile(data)
	if err != nil {
		return models.ImportJob{}, apperr.Invalid("Can't read the file: " + err.Error())
	}

	job, err := crud.CreateImportJob(core.DB, models.ImportJob{
		UserId:   user.Id,
		Kind:     KindFile,
		Status:   models.ImportRunning,
		FileName: name,
		Target:   target,
		Total:    len(scrobbles) + skipped,
		Skipped:  skipped,
	})
	if err != nil {
		return models.ImportJob{}, err
	}

	go storeFile(job, scrobbles)

	return job, nil
}

func storeFile(job models.ImportJob, scrobbles []scrobble_service.Scrobble) {
	resolver := scrobble_service.NewResolver(core.DB)

	for start := 0; start < len(scrobbles); start += batchSize {
		end := min(start+batchSize, len(scrobbles))

		var imported, skipped int
		var err error
		if job.Target == models.ImportLoved {
			imported, skipped, err = storeLovedBatch(resolver, job.UserId, scrobbles[start:end])
		} else {
			imported, skipped, err = storeBatch(resolver, job.UserId, scrobbles[start:end], "file-import")
		}
		if err != nil {
			log.Printf("Import %d: %v", job.Id, err)
			crud.FinishImportJob(core.DB, job.Id, models.ImportFailed, "Database error", time.Now())
			return
		}

		job.Imported += imported
		job.Skipped += skipped
		job.Page++

		alive, err := crud.SaveImportProgress(core.DB, job, time.Now())
		if err != nil || !alive {
			return
		}
	}

	crud.FinishImportJob(core.DB, job.Id, models.ImportDone, "", time.Now())
}

// ---- background import from the API ----

var wake = make(chan struct{}, 1)

// Wake tells the worker that a new job is queued.
func Wake() {
	select {
	case wake <- struct{}{}:
	default:
	}
}

func WakeChannel() <-chan struct{} {
	return wake
}

func PrepareWorker() error {
	return crud.FailInterruptedFileImports(core.DB, time.Now())
}

// RunNext processes one queued job; false means there was nothing to do.
func RunNext(ctx context.Context) (bool, error) {
	job, err := crud.TakeImportJob(core.DB, time.Now())
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	log.Printf("Import %d of the last.fm user %q is started (page %d)", job.Id, job.LastfmUser, job.Page)

	status, message := runLastfm(ctx, job)
	if status == "" {
		// the service is stopping, the job continues after the restart
		crud.ReleaseImportJob(core.DB, job.Id, time.Now())
		return true, nil
	}

	log.Printf("Import %d is finished: %s %s", job.Id, status, message)
	return true, crud.FinishImportJob(core.DB, job.Id, status, message, time.Now())
}

func fetchPage(ctx context.Context, client *lastfm.Client, job models.ImportJob, page int) (lastfm.RecentTracks, error) {
	var from, to int64
	if job.FromTs != nil {
		from = *job.FromTs
	}
	if job.ToTs != nil {
		to = *job.ToTs
	}

	for attempt := 0; ; attempt++ {
		result, err := client.GetRecentTracks(ctx, job.LastfmUser, page, pageSize, from, to)
		if err == nil || !lastfm.IsTemporary(err) || attempt >= len(retryDelays) || ctx.Err() != nil {
			return result, err
		}

		log.Printf("Import %d, page %d: %v (retry in %s)", job.Id, page, err, retryDelays[attempt])
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		case <-time.After(retryDelays[attempt]):
		}
	}
}

// runLastfm returns the final status of the job ("" - interrupted).
func runLastfm(ctx context.Context, job models.ImportJob) (string, string) {
	client := lastfm.NewClient(job.ApiKey)
	if job.ApiUrl != "" {
		client.BaseURL = job.ApiUrl
	}

	// the end of the period is fixed: new plays must not shift the pages
	if job.ToTs == nil {
		to := time.Now().Unix()
		job.ToTs = &to
	}

	resolver := scrobble_service.NewResolver(core.DB)

	for page := job.Page + 1; ; page++ {
		result, err := fetchPage(ctx, client, job, page)
		if ctx.Err() != nil {
			return "", ""
		}
		if err != nil {
			var apiError *lastfm.ApiError
			if errors.As(err, &apiError) {
				return models.ImportFailed, apiError.Message
			}
			return models.ImportFailed, fmt.Sprintf("Can't load page %d: %v", page, err)
		}

		scrobbles, skipped := fromLastfm(result.Track)
		imported, skippedStored, err := storeBatch(resolver, job.UserId, scrobbles, "lastfm-import")
		if err != nil {
			log.Printf("Import %d: %v", job.Id, err)
			return models.ImportFailed, "Database error"
		}

		job.Page = page
		job.TotalPages = result.TotalPages()
		job.Total = result.Total()
		job.Imported += imported
		job.Skipped += skipped + skippedStored

		alive, err := crud.SaveImportProgress(core.DB, job, time.Now())
		if err != nil {
			return models.ImportFailed, "Database error"
		}
		if !alive {
			return models.ImportCanceled, ""
		}

		if page >= job.TotalPages || len(result.Track) == 0 {
			return models.ImportDone, ""
		}

		select {
		case <-ctx.Done():
			return "", ""
		case <-time.After(pageDelay):
		}
	}
}
