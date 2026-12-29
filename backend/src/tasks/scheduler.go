// Package tasks runs the background jobs:
//
//	importer      -> imports the history from last.fm
//	covers        -> looks for the covers of the albums
//	housekeeping  -> removes expired sessions, codes and "now playing" marks
package tasks

import (
	"context"
	"log"
	"sync"
	"time"

	"openfm/src/core"
	"openfm/src/services/auth_service"
	"openfm/src/services/cover_service"
	"openfm/src/services/import_service"
	"openfm/src/services/scrobble_service"
	"openfm/src/services/session_service"
)

// Start launches all jobs. They stop when ctx is cancelled; wait for the
// returned WaitGroup to be sure that nothing is running any more.
func Start(ctx context.Context) *sync.WaitGroup {
	var wg sync.WaitGroup

	run := func(name string, every time.Duration, wake <-chan struct{}, job func() error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			loop(ctx, name, every, wake, job)
		}()
	}

	if err := import_service.PrepareWorker(); err != nil {
		log.Printf("Task importer: %v", err)
	}

	run("importer", 10*time.Second, import_service.WakeChannel(), func() error {
		for ctx.Err() == nil {
			found, err := import_service.RunNext(ctx)
			if err != nil || !found {
				return err
			}
		}
		return nil
	})

	if core.Cfg.CoverSearch {
		run("covers", time.Minute, nil, func() error {
			for ctx.Err() == nil {
				handled, err := cover_service.RunBatch(ctx)
				if err != nil || handled == 0 {
					return err
				}
			}
			return nil
		})
	}

	run("db clear", 5*time.Minute, nil, func() error {
		if err := session_service.ClearExpiredSessions(); err != nil {
			return err
		}
		if err := scrobble_service.ClearExpiredNowPlaying(); err != nil {
			return err
		}
		return auth_service.ClearExpiredCodes()
	})

	return &wg
}

func loop(ctx context.Context, name string, every time.Duration, wake <-chan struct{}, job func() error) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()

	for {
		safeRun(name, job)

		select {
		case <-ctx.Done():
			return
		case <-wake:
		case <-ticker.C:
		}
	}
}

func safeRun(name string, job func() error) {
	defer func() {
		if p := recover(); p != nil {
			log.Printf("Task %s panic: %v", name, p)
		}
	}()

	if err := job(); err != nil {
		log.Printf("Task %s error: %v", name, err)
	}
}
