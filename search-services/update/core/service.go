package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
)

type Service struct {
	log         *slog.Logger
	db          DB
	xkcd        XKCD
	words       Words
	publisher   EventPublisher
	concurrency int
	isUpdating  atomic.Bool
}

func NewService(
	log *slog.Logger, db DB, xkcd XKCD, words Words, publisher EventPublisher, concurrency int,
) (*Service, error) {
	if concurrency < 1 {
		return nil, fmt.Errorf("wrong concurrency specified: %d", concurrency)
	}
	return &Service{
		log:         log,
		db:          db,
		xkcd:        xkcd,
		words:       words,
		publisher:   publisher,
		concurrency: concurrency,
	}, nil
}

func (s *Service) Update(ctx context.Context) (err error) {
	if !s.isUpdating.CompareAndSwap(false, true) {
		return ErrAlreadyExists
	}
	defer s.isUpdating.Store(false)

	s.log.Info("starting update process")

	lastID, existingIDs, err := s.getUpdateData(ctx)
	if err != nil {
		return err
	}

	comicIDs := getChanMissingIDs(lastID, existingIDs)

	s.log.Info("fetching new comics", "count", len(comicIDs))

	var wg sync.WaitGroup
	errChan := make(chan error, len(comicIDs))
	var isComicAdded atomic.Bool

	for i := 0; i < s.concurrency; i++ {
		wg.Go(func() {
			for id := range comicIDs {
				select {
				case <-ctx.Done():
					s.log.Info("context cancelled", "worker", i)
					return
				default:
					s.log.Debug("processing comic", "worker", i, "id", id)
					if err := s.processComic(ctx, id); err != nil {
						s.log.Error("failed to process comic", "worker", i, "id", id, "error", err)
						if !errors.Is(err, ErrNotFound) {
							errChan <- fmt.Errorf("failed to process comic %d: %w", id, err)
						}
						continue
					}
					isComicAdded.Store(true)
				}
			}
		})
	}

	wg.Wait()
	close(errChan)

	if isComicAdded.Load() {
		err = s.publisher.PublishUpdatedEvent()
		if err != nil {
			s.log.Error("failed to publish updated event", "error", err)
		}
	}

	errs := make([]error, 0, len(errChan))
	for err := range errChan {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		s.log.Error("update completed with errors", "error_count", len(errs))
		return fmt.Errorf("update completed with %d errors: %w", len(errs), errors.Join(errs...))
	}

	s.log.Info("update completed successfully")
	return nil
}

func (s *Service) getUpdateData(ctx context.Context) (int, []int, error) {
	lastID, err := s.xkcd.LastID(ctx)
	if err != nil {
		s.log.Error("failed to get last comic ID", "error", err)
		return 0, nil, fmt.Errorf("failed to get last comic ID: %w", err)
	}

	existingIDs, err := s.db.IDsSorted(ctx)
	if err != nil {
		s.log.Error("failed to get existing IDs", "error", err)
		return 0, nil, fmt.Errorf("failed to get existing IDs: %w", err)
	}

	return lastID, existingIDs, nil
}

func getChanMissingIDs(lastID int, existingIDs []int) chan int {
	idsToFetch := make([]int, 0, lastID-len(existingIDs))
	existingIdx := 0

	for id := 1; id <= lastID; id++ {
		if existingIdx < len(existingIDs) && existingIDs[existingIdx] == id {
			existingIdx++
			continue
		}
		idsToFetch = append(idsToFetch, id)
	}

	comicIDs := make(chan int, len(idsToFetch))
	for _, id := range idsToFetch {
		comicIDs <- id
	}
	close(comicIDs)

	return comicIDs
}

func (s *Service) processComic(ctx context.Context, id int) error {
	info, err := s.xkcd.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			s.log.Error("comic info not found (comic added to db with status_ok = false)", "error", err)
			if err = s.saveComicNotFound(ctx, id); err != nil {
				return err
			}
			return nil
		}
		s.log.Error("failed to get comic info", "error", err, "id", id)
		return fmt.Errorf("failed to get comic info: %w", err)
	}

	textToProcess := fmt.Sprintf("%s %s %s %s", info.Title, info.Alt, info.Transcript, info.SafeTitle)

	words, err := s.words.Norm(ctx, textToProcess)
	if err != nil {
		s.log.Error("failed to normalize words", "error", err)
		return fmt.Errorf("failed to normalize words: %w", err)
	}

	if err = s.saveComic(ctx, info, words); err != nil {
		return err
	}

	return nil
}

func (s *Service) saveComic(ctx context.Context, info XKCDInfo, words []string) error {
	comic := Comics{
		ID:       info.ID,
		URL:      &info.URL,
		Words:    words,
		ImageURL: &info.ImageURL,
		Date:     info.Date,
		StatusOK: true,
	}

	if err := s.db.Save(ctx, comic); err != nil {
		s.log.Error("failed to save comic to database", "error", err)
		return fmt.Errorf("failed to save comic to database: %w", err)
	}

	return nil
}

func (s *Service) saveComicNotFound(ctx context.Context, id int) error {
	comic := Comics{
		ID:       id,
		StatusOK: false,
	}

	if err := s.db.Save(ctx, comic); err != nil {
		s.log.Error("failed to save comic to database", "error", err)
		return fmt.Errorf("failed to save comic to database: %w", err)
	}

	return nil
}

func (s *Service) Stats(ctx context.Context) (ServiceStats, error) {
	comicsTotal, err := s.xkcd.LastID(ctx)
	if err != nil {
		return ServiceStats{}, err
	}

	dbStats, err := s.db.Stats(ctx)
	if err != nil {
		return ServiceStats{}, err
	}

	stats := ServiceStats{
		DBStats: DBStats{
			WordsTotal:    dbStats.WordsTotal,
			WordsUnique:   dbStats.WordsUnique,
			ComicsFetched: dbStats.ComicsFetched,
		},
		ComicsTotal: comicsTotal,
	}

	return stats, nil
}

func (s *Service) Status(ctx context.Context) ServiceStatus {
	if s.isUpdating.Load() {
		return StatusRunning
	}
	return StatusIdle
}

func (s *Service) Drop(ctx context.Context) error {
	err := s.db.Drop(ctx)
	if err != nil {
		s.log.Error("failed to drop db", "error", err)
		return fmt.Errorf("failed to drop db: %w", err)
	}

	err = s.publisher.PublishResetEvent()
	if err != nil {
		s.log.Error("failed to publish reset event", "error", err)
	}
	return nil
}
