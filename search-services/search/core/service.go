package core

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"sync/atomic"
)

const SearchLimitAll = -1

type Service struct {
	log             *slog.Logger
	db              DB
	words           Words
	indexWordIDs    map[string][]int64
	indexWordsCount map[int64]int64
	indexMu         sync.RWMutex
	indexIsBuilding atomic.Bool
}

func NewService(log *slog.Logger, db DB, words Words) (*Service, error) {
	return &Service{
		log:             log,
		db:              db,
		words:           words,
		indexWordIDs:    make(map[string][]int64),
		indexWordsCount: make(map[int64]int64),
	}, nil
}

func (s *Service) search(ctx context.Context, phrase string, limit int64, funcGetComics func(context.Context, []string, int64, bool) ([]Comic, error)) ([]Comic, error) {
	all := limit == SearchLimitAll
	if !all {
		if limit < 0 {
			s.log.Error("invalid limit value", "limit", limit)
			return nil, fmt.Errorf("invalid limit value: %d", limit)
		}

		if limit == 0 {
			return []Comic{}, nil
		}
	}

	words, err := s.words.Norm(ctx, phrase)
	if err != nil {
		s.log.Error("failed to norm words", "error", err, "phrase", phrase)
		return nil, fmt.Errorf("failed to norm words: %w", err)
	}

	s.log.Debug("norm words", "phrase", phrase, "words", words)

	comics, err := funcGetComics(ctx, words, limit, all)
	if err != nil {
		s.log.Error("failed to select comics by words", "error", err, "words", words, "limit", limit)
		return nil, fmt.Errorf("failed to select comics by words: %w", err)
	}

	return comics, nil
}

func (s *Service) Search(ctx context.Context, phrase string, limit int64) ([]Comic, error) {
	return s.search(ctx, phrase, limit, s.db.SelectByWords)
}

func (s *Service) ISearch(ctx context.Context, phrase string, limit int64) ([]Comic, error) {
	return s.search(ctx, phrase, limit, s.getComicsByWordsIndex)
}

func (s *Service) getComicsByWordsIndex(ctx context.Context, searchWords []string, limit int64, all bool) ([]Comic, error) {
	s.indexMu.RLock()
	comicMatchCount := make(map[int64]int64)
	for _, word := range searchWords {
		for _, id := range s.indexWordIDs[word] {
			comicMatchCount[id]++
		}
	}

	countIDs := len(comicMatchCount)
	ranks := make([]comicRank, 0, countIDs)
	for id, count := range comicMatchCount {
		ranks = append(ranks, comicRank{
			ID:         id,
			MatchCount: count,
			WordCount:  s.indexWordsCount[id],
		})
	}
	s.indexMu.RUnlock()

	sortRanks(ranks)

	if !all && limit < int64(countIDs) {
		ranks = ranks[:limit]
	}

	ids := make([]int64, len(ranks))
	for i, rank := range ranks {
		ids[i] = rank.ID
	}

	comics, err := s.db.SelectComicsByIDsPreserveOrder(ctx, ids)
	if err != nil {
		s.log.Error("failed to select comics by ids", "error", err, "ids", ids)
		return nil, fmt.Errorf("failed to select comics by ids: %w", err)
	}

	return comics, nil
}

type comicRank struct {
	ID         int64
	MatchCount int64
	WordCount  int64
}

func sortRanks(ranks []comicRank) {
	sort.Slice(ranks, func(i, j int) bool {
		if ranks[i].MatchCount != ranks[j].MatchCount {
			return ranks[i].MatchCount > ranks[j].MatchCount
		}
		if ranks[i].WordCount != ranks[j].WordCount {
			return ranks[i].WordCount < ranks[j].WordCount
		}
		return ranks[i].ID > ranks[j].ID
	})
}

func (s *Service) BuildIndex(ctx context.Context) error {
	if !s.indexIsBuilding.CompareAndSwap(false, true) {
		return ErrAlreadyExists
	}
	defer s.indexIsBuilding.Store(false)

	wordToIDs, idToLength, err := s.db.SelectComicsIndexData(ctx)
	if err != nil {
		s.log.Error("failed to select comics data for index", "error", err)
		return fmt.Errorf("failed to select comics data for index: %w", err)
	}

	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	s.indexWordIDs = wordToIDs
	s.indexWordsCount = idToLength

	s.log.Info("index was successfully built", "unique_words", len(wordToIDs), "comics_count", len(idToLength))
	return nil
}

func (s *Service) ClearIndex(_ context.Context) error {
	if !s.indexIsBuilding.CompareAndSwap(false, true) {
		return ErrAlreadyExists
	}
	defer s.indexIsBuilding.Store(false)

	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	s.indexWordIDs = make(map[string][]int64)
	s.indexWordsCount = make(map[int64]int64)

	s.log.Info("index was successfully clear")
	return nil
}

// AddToFavorites добавляет комикс в избранное пользователя
func (s *Service) AddToFavorites(ctx context.Context, userName string, comicID int64) error {
	if userName == "" {
		return fmt.Errorf("user name cannot be empty")
	}

	if comicID <= 0 {
		return fmt.Errorf("invalid comic ID: %d", comicID)
	}

	err := s.db.AddFavorite(ctx, userName, comicID)
	if err != nil {
		s.log.Error("failed to add favorite",
			"user", userName,
			"comic_id", comicID,
			"error", err)
		return fmt.Errorf("failed to add favorite: %w", err)
	}

	s.log.Info("comic added to favorites",
		"user", userName,
		"comic_id", comicID)

	return nil
}

// RemoveFromFavorites удаляет комикс из избранного пользователя
func (s *Service) RemoveFromFavorites(ctx context.Context, userName string, comicID int64) error {
	if userName == "" {
		return fmt.Errorf("user name cannot be empty")
	}

	if comicID <= 0 {
		return fmt.Errorf("invalid comic ID: %d", comicID)
	}

	err := s.db.RemoveFavorite(ctx, userName, comicID)
	if err != nil {
		s.log.Error("failed to remove favorite",
			"user", userName,
			"comic_id", comicID,
			"error", err)
		return fmt.Errorf("failed to remove favorite: %w", err)
	}

	s.log.Info("comic removed from favorites",
		"user", userName,
		"comic_id", comicID)

	return nil
}

// GetFavorites возвращает все избранные комиксы пользователя
func (s *Service) GetFavorites(ctx context.Context, userName string) ([]Comic, error) {
	if userName == "" {
		return nil, fmt.Errorf("user name cannot be empty")
	}

	comics, err := s.db.GetFavorites(ctx, userName)
	if err != nil {
		s.log.Error("failed to get favorites",
			"user", userName,
			"error", err)
		return nil, fmt.Errorf("failed to get favorites: %w", err)
	}

	s.log.Info("favorites retrieved",
		"user", userName,
		"count", len(comics))

	return comics, nil
}
