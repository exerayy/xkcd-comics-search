package core

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNewService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	logger := discardLogger()
	mockDB := NewMockDB(ctrl)
	mockWords := NewMockWords(ctrl)

	service, err := NewService(logger, mockDB, mockWords)

	assert.NoError(t, err)
	assert.NotNil(t, service)
	assert.Equal(t, logger, service.log)
	assert.Equal(t, mockDB, service.db)
	assert.Equal(t, mockWords, service.words)
	assert.NotNil(t, service.indexWordIDs)
	assert.NotNil(t, service.indexWordsCount)
	assert.Empty(t, service.indexWordIDs)
	assert.Empty(t, service.indexWordsCount)
}

func TestService_Search(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	mockDB := NewMockDB(ctrl)
	mockWords := NewMockWords(ctrl)

	tests := []struct {
		name           string
		phrase         string
		limit          int64
		normWords      []string
		normErr        error
		dbComics       []Comic
		dbErr          error
		expectedComics []Comic
		expectedErr    bool
		errContains    string
	}{
		{
			name:           "success with limit",
			phrase:         "test phrase",
			limit:          10,
			normWords:      []string{"test", "phrase"},
			dbComics:       []Comic{{ID: 1, ImageURL: "url1"}, {ID: 2, ImageURL: "url2"}},
			expectedComics: []Comic{{ID: 1, ImageURL: "url1"}, {ID: 2, ImageURL: "url2"}},
		},
		{
			name:        "invalid negative limit",
			phrase:      "test",
			limit:       -5,
			expectedErr: true,
			errContains: "invalid limit value",
		},
		{
			name:           "zero limit returns empty",
			phrase:         "test",
			limit:          0,
			expectedComics: []Comic{},
		},
		{
			name:        "norm error",
			phrase:      "test",
			limit:       10,
			normWords:   nil,
			normErr:     errors.New("norm error"),
			expectedErr: true,
			errContains: "failed to norm words",
		},
		{
			name:        "db error",
			phrase:      "test",
			limit:       10,
			normWords:   []string{"test"},
			dbComics:    nil,
			dbErr:       errors.New("db error"),
			expectedErr: true,
			errContains: "failed to select comics by words",
		},
		{
			name:           "search all with SearchLimitAll",
			phrase:         "test",
			limit:          SearchLimitAll,
			normWords:      []string{"test"},
			dbComics:       []Comic{{ID: 1, ImageURL: "url1"}},
			expectedComics: []Comic{{ID: 1, ImageURL: "url1"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := discardLogger()
			service, _ := NewService(logger, mockDB, mockWords)

			if tt.expectedErr && tt.errContains == "invalid limit value" {
				comics, err := service.Search(ctx, tt.phrase, tt.limit)
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, comics)
				return
			}

			if tt.limit == 0 {
				comics, err := service.Search(ctx, tt.phrase, tt.limit)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedComics, comics)
				return
			}

			mockWords.EXPECT().
				Norm(ctx, tt.phrase).
				Return(tt.normWords, tt.normErr).
				Times(1)

			if tt.normErr == nil {
				all := tt.limit == SearchLimitAll
				mockDB.EXPECT().
					SelectByWords(ctx, tt.normWords, tt.limit, all).
					Return(tt.dbComics, tt.dbErr).
					Times(1)
			}

			comics, err := service.Search(ctx, tt.phrase, tt.limit)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedComics, comics)
			}
		})
	}
}

func TestService_ISearch(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	mockDB := NewMockDB(ctrl)
	mockWords := NewMockWords(ctrl)

	tests := []struct {
		name            string
		phrase          string
		limit           int64
		normWords       []string
		normErr         error
		indexWordIDs    map[string][]int64
		indexWordsCount map[int64]int64
		dbComics        []Comic
		dbErr           error
		expectedComics  []Comic
		expectedErr     bool
		errContains     string
	}{
		{
			name:      "success with index search",
			phrase:    "test phrase",
			limit:     10,
			normWords: []string{"test", "phrase"},
			indexWordIDs: map[string][]int64{
				"test":   {1, 3},
				"phrase": {2, 3},
			},
			indexWordsCount: map[int64]int64{
				1: 5,
				2: 7,
				3: 10,
			},
			dbComics: []Comic{
				{ID: 3, ImageURL: "url3"},
				{ID: 1, ImageURL: "url1"},
				{ID: 2, ImageURL: "url2"},
			},
			expectedComics: []Comic{
				{ID: 3, ImageURL: "url3"},
				{ID: 1, ImageURL: "url1"},
				{ID: 2, ImageURL: "url2"},
			},
		},
		{
			name:        "invalid negative limit",
			phrase:      "test",
			limit:       -5,
			expectedErr: true,
			errContains: "invalid limit value",
		},
		{
			name:           "zero limit returns empty",
			phrase:         "test",
			limit:          0,
			expectedComics: []Comic{},
		},
		{
			name:        "norm error",
			phrase:      "test",
			limit:       10,
			normErr:     errors.New("norm error"),
			expectedErr: true,
			errContains: "failed to norm words",
		},
		{
			name:      "db error in index search",
			phrase:    "test",
			limit:     10,
			normWords: []string{"test"},
			indexWordIDs: map[string][]int64{
				"test": {1},
			},
			indexWordsCount: map[int64]int64{
				1: 5,
			},
			dbErr:       errors.New("db error"),
			expectedErr: true,
			errContains: "failed to select comics by ids",
		},
		{
			name:      "search all with index",
			phrase:    "test",
			limit:     SearchLimitAll,
			normWords: []string{"test"},
			indexWordIDs: map[string][]int64{
				"test": {1, 2},
			},
			indexWordsCount: map[int64]int64{
				1: 5,
				2: 7,
			},
			dbComics: []Comic{
				{ID: 1, ImageURL: "url1"},
				{ID: 2, ImageURL: "url2"},
			},
			expectedComics: []Comic{
				{ID: 1, ImageURL: "url1"},
				{ID: 2, ImageURL: "url2"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := discardLogger()
			service, _ := NewService(logger, mockDB, mockWords)

			if tt.expectedErr && tt.errContains == "invalid limit value" {
				comics, err := service.ISearch(ctx, tt.phrase, tt.limit)
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, comics)
				return
			}

			if tt.limit == 0 {
				comics, err := service.ISearch(ctx, tt.phrase, tt.limit)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedComics, comics)
				return
			}

			mockWords.EXPECT().
				Norm(ctx, tt.phrase).
				Return(tt.normWords, tt.normErr).
				Times(1)

			if tt.normErr == nil {
				service.indexWordIDs = tt.indexWordIDs
				service.indexWordsCount = tt.indexWordsCount

				if len(tt.indexWordIDs) > 0 {
					var expectedIDs []int64
					if len(tt.expectedComics) > 0 {
						for _, comic := range tt.expectedComics {
							expectedIDs = append(expectedIDs, comic.ID)
						}
					} else if tt.expectedErr {
						comicMatchCount := make(map[int64]int64)
						for _, word := range tt.normWords {
							for _, id := range tt.indexWordIDs[word] {
								comicMatchCount[id]++
							}
						}
						ranks := make([]comicRank, 0, len(comicMatchCount))
						for id, count := range comicMatchCount {
							ranks = append(ranks, comicRank{
								ID:         id,
								MatchCount: count,
								WordCount:  tt.indexWordsCount[id],
							})
						}
						sortRanks(ranks)
						if tt.limit != SearchLimitAll && tt.limit < int64(len(ranks)) {
							ranks = ranks[:tt.limit]
						}
						for _, rank := range ranks {
							expectedIDs = append(expectedIDs, rank.ID)
						}
					}

					mockDB.EXPECT().
						SelectComicsByIDsPreserveOrder(ctx, gomock.Any()).
						DoAndReturn(func(ctx context.Context, ids []int64) ([]Comic, error) {
							return tt.dbComics, tt.dbErr
						}).
						Times(1)
				}
			}

			comics, err := service.ISearch(ctx, tt.phrase, tt.limit)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedComics, comics)
			}
		})
	}
}

func TestService_SortRanks(t *testing.T) {
	tests := []struct {
		name     string
		input    []comicRank
		expected []comicRank
	}{
		{
			name: "sort by match count desc",
			input: []comicRank{
				{ID: 1, MatchCount: 2, WordCount: 10},
				{ID: 2, MatchCount: 5, WordCount: 10},
				{ID: 3, MatchCount: 1, WordCount: 10},
			},
			expected: []comicRank{
				{ID: 2, MatchCount: 5, WordCount: 10},
				{ID: 1, MatchCount: 2, WordCount: 10},
				{ID: 3, MatchCount: 1, WordCount: 10},
			},
		},
		{
			name: "sort by word count asc when match count equal",
			input: []comicRank{
				{ID: 1, MatchCount: 3, WordCount: 15},
				{ID: 2, MatchCount: 3, WordCount: 5},
				{ID: 3, MatchCount: 3, WordCount: 10},
			},
			expected: []comicRank{
				{ID: 2, MatchCount: 3, WordCount: 5},
				{ID: 3, MatchCount: 3, WordCount: 10},
				{ID: 1, MatchCount: 3, WordCount: 15},
			},
		},
		{
			name: "sort by id desc when match count and word count equal",
			input: []comicRank{
				{ID: 10, MatchCount: 2, WordCount: 5},
				{ID: 20, MatchCount: 2, WordCount: 5},
				{ID: 5, MatchCount: 2, WordCount: 5},
			},
			expected: []comicRank{
				{ID: 20, MatchCount: 2, WordCount: 5},
				{ID: 10, MatchCount: 2, WordCount: 5},
				{ID: 5, MatchCount: 2, WordCount: 5},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sortRanks(tt.input)
			assert.Equal(t, tt.expected, tt.input)
		})
	}
}

func TestService_BuildIndex(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	mockDB := NewMockDB(ctrl)
	mockWords := NewMockWords(ctrl)

	t.Run("success build index", func(t *testing.T) {
		logger := discardLogger()
		service, _ := NewService(logger, mockDB, mockWords)

		expectedWordIDs := map[string][]int64{
			"word1": {1, 2},
			"word2": {2, 3},
		}
		expectedIDLength := map[int64]int64{
			1: 50,
			2: 70,
			3: 40,
		}

		mockDB.EXPECT().
			SelectComicsIndexData(ctx).
			Return(expectedWordIDs, expectedIDLength, nil).
			Times(1)

		err := service.BuildIndex(ctx)

		assert.NoError(t, err)
		assert.Equal(t, expectedWordIDs, service.indexWordIDs)
		assert.Equal(t, expectedIDLength, service.indexWordsCount)
	})

	t.Run("build index already in progress", func(t *testing.T) {
		logger := discardLogger()
		service, _ := NewService(logger, mockDB, mockWords)
		service.indexIsBuilding.Store(true)

		err := service.BuildIndex(ctx)

		assert.Error(t, err)
		assert.Equal(t, ErrAlreadyExists, err)
	})

	t.Run("db error during build", func(t *testing.T) {
		logger := discardLogger()
		service, _ := NewService(logger, mockDB, mockWords)

		dbErr := errors.New("db connection error")
		mockDB.EXPECT().
			SelectComicsIndexData(ctx).
			Return(nil, nil, dbErr).
			Times(1)

		err := service.BuildIndex(ctx)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to select comics data for index")
	})
}

func TestService_ClearIndex(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	mockDB := NewMockDB(ctrl)
	mockWords := NewMockWords(ctrl)

	t.Run("success clear index", func(t *testing.T) {
		logger := discardLogger()
		service, _ := NewService(logger, mockDB, mockWords)

		service.indexWordIDs = map[string][]int64{"test": {1, 2}}
		service.indexWordsCount = map[int64]int64{1: 10, 2: 20}

		err := service.ClearIndex(ctx)

		assert.NoError(t, err)
		assert.Empty(t, service.indexWordIDs)
		assert.Empty(t, service.indexWordsCount)
	})

	t.Run("clear index already in progress", func(t *testing.T) {
		logger := discardLogger()
		service, _ := NewService(logger, mockDB, mockWords)
		service.indexIsBuilding.Store(true)

		err := service.ClearIndex(ctx)

		assert.Error(t, err)
		assert.Equal(t, ErrAlreadyExists, err)
	})
}

func TestService_ConcurrentAccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	mockDB := NewMockDB(ctrl)
	mockWords := NewMockWords(ctrl)

	t.Run("concurrent build index", func(t *testing.T) {
		logger := discardLogger()
		service, _ := NewService(logger, mockDB, mockWords)

		var wg sync.WaitGroup
		results := make([]error, 3)
		startCh := make(chan struct{})

		mockDB.EXPECT().
			SelectComicsIndexData(ctx).
			Return(map[string][]int64{}, map[int64]int64{}, nil).
			Times(1)

		for i := 0; i < 3; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				<-startCh
				results[index] = service.BuildIndex(ctx)
			}(i)
		}

		close(startCh)
		wg.Wait()

		successCount := 0
		for _, err := range results {
			if err == nil {
				successCount++
			} else {
				assert.Equal(t, ErrAlreadyExists, err)
			}
		}
		assert.Equal(t, 1, successCount)
	})
}
