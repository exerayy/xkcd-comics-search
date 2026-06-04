package core

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNewService(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	tests := []struct {
		name        string
		concurrency int
		wantErr     bool
	}{
		{
			name:        "invalid concurrency",
			concurrency: 0,
			wantErr:     true,
		},
		{
			name:        "valid concurrency",
			concurrency: 5,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := NewService(nil, mockDB, mockXKCD, mockWords, mockPublisher, tt.concurrency)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, service)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, service)
			}
		})
	}
}

func TestService_Update_AlreadyRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	service, err := NewService(nil, mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	// Устанавливаем флаг обновления
	service.isUpdating.Store(true)

	err = service.Update(context.Background())
	assert.ErrorIs(t, err, ErrAlreadyExists)
}

func TestService_Update_GetUpdateDataError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(0, errors.New("xkcd error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Update(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get last comic ID")
}

func TestService_Update_NoNewComics(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(3, nil)
	mockDB.EXPECT().IDsSorted(gomock.Any()).Return([]int{1, 2, 3}, nil)

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Update(context.Background())
	assert.NoError(t, err)
}

func TestService_Update_ProcessComic_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	comicInfo := XKCDInfo{
		ID:         2,
		URL:        "https://xkcd.com/2",
		Title:      "Test",
		Alt:        "Alt",
		Transcript: "Transcript",
		SafeTitle:  "Safe",
		Date:       &time.Time{},
	}

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(3, nil)
	mockDB.EXPECT().IDsSorted(gomock.Any()).Return([]int{1}, nil)

	mockXKCD.EXPECT().Get(gomock.Any(), 2).Return(comicInfo, nil)
	mockXKCD.EXPECT().Get(gomock.Any(), 3).Return(comicInfo, nil)

	mockWords.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"word1", "word2"}, nil).Times(2)

	mockDB.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil).Times(2)
	mockPublisher.EXPECT().PublishUpdatedEvent().Return(nil)

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 2)
	require.NoError(t, err)

	err = service.Update(context.Background())
	assert.NoError(t, err)
}

func TestService_Update_ProcessComic_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(2, nil)
	mockDB.EXPECT().IDsSorted(gomock.Any()).Return([]int{1}, nil)

	mockXKCD.EXPECT().Get(gomock.Any(), 2).Return(XKCDInfo{}, ErrNotFound)

	mockDB.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	mockPublisher.EXPECT().PublishUpdatedEvent().Return(nil)

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Update(context.Background())
	assert.NoError(t, err)
}

func TestService_Update_ProcessComic_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(2, nil)
	mockDB.EXPECT().IDsSorted(gomock.Any()).Return([]int{1}, nil)

	mockXKCD.EXPECT().Get(gomock.Any(), 2).Return(XKCDInfo{}, errors.New("network error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Update(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "update completed with 1 errors")
}

func TestService_Update_ContextCancelled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(10, nil)
	mockDB.EXPECT().IDsSorted(gomock.Any()).Return([]int{}, nil)

	mockXKCD.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, id int) (XKCDInfo, error) {
			// Имитируем долгую обработку, чтобы контекст успел отмениться
			time.Sleep(50 * time.Millisecond)
			return XKCDInfo{}, context.Canceled
		},
	).AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Update(ctx)
	assert.NoError(t, err)
}

func TestService_Update_PublishEventError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	comicInfo := XKCDInfo{
		ID:         2,
		URL:        "https://xkcd.com/2",
		Title:      "Test",
		Alt:        "Alt",
		Transcript: "Transcript",
		SafeTitle:  "Safe",
	}

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(2, nil)
	mockDB.EXPECT().IDsSorted(gomock.Any()).Return([]int{1}, nil)
	mockXKCD.EXPECT().Get(gomock.Any(), 2).Return(comicInfo, nil)
	mockWords.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"word1"}, nil)
	mockDB.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

	mockPublisher.EXPECT().PublishUpdatedEvent().Return(errors.New("publish error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Update(context.Background())
	assert.NoError(t, err)
}

func TestService_Update_GetExistingIDsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(52, nil)
	mockDB.EXPECT().IDsSorted(gomock.Any()).Return(nil, errors.New("db error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Update(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get existing IDs")
}

func TestService_Stats(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(100, nil)
	mockDB.EXPECT().Stats(gomock.Any()).Return(DBStats{
		WordsTotal:    1000,
		WordsUnique:   500,
		ComicsFetched: 50,
	}, nil)

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	stats, err := service.Stats(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 100, stats.ComicsTotal)
	assert.Equal(t, 1000, stats.WordsTotal)
	assert.Equal(t, 500, stats.WordsUnique)
	assert.Equal(t, 50, stats.ComicsFetched)
}

func TestService_Stats_XKCDError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(0, errors.New("xkcd error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	_, err = service.Stats(context.Background())
	assert.Error(t, err)
}

func TestService_Stats_DBError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(100, nil)
	mockDB.EXPECT().Stats(gomock.Any()).Return(DBStats{}, errors.New("db error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	_, err = service.Stats(context.Background())
	assert.Error(t, err)
}

func TestService_Status(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	service, err := NewService(nil, mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	assert.Equal(t, StatusIdle, service.Status(context.Background()))

	service.isUpdating.Store(true)
	assert.Equal(t, StatusRunning, service.Status(context.Background()))
}

func TestService_Drop_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockDB.EXPECT().Drop(gomock.Any()).Return(nil)
	mockPublisher.EXPECT().PublishResetEvent().Return(nil)

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Drop(context.Background())
	assert.NoError(t, err)
}

func TestService_Drop_DBError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockDB.EXPECT().Drop(gomock.Any()).Return(errors.New("db error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Drop(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to drop db")
}

func TestService_Drop_PublishError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockDB.EXPECT().Drop(gomock.Any()).Return(nil)
	mockPublisher.EXPECT().PublishResetEvent().Return(errors.New("publish error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Drop(context.Background())
	assert.NoError(t, err)
}

func TestGetChanMissingIDs(t *testing.T) {
	tests := []struct {
		name        string
		lastID      int
		existingIDs []int
		expectedIDs []int
	}{
		{
			name:        "all ids exist",
			lastID:      3,
			existingIDs: []int{1, 2, 3},
			expectedIDs: []int{},
		},
		{
			name:        "some ids missing",
			lastID:      5,
			existingIDs: []int{1, 3, 5},
			expectedIDs: []int{2, 4},
		},
		{
			name:        "no existing ids",
			lastID:      3,
			existingIDs: []int{},
			expectedIDs: []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := getChanMissingIDs(tt.lastID, tt.existingIDs)
			result := make([]int, 0, len(ch))
			for id := range ch {
				result = append(result, id)
			}
			assert.Equal(t, tt.expectedIDs, result)
		})
	}
}

func TestService_ProcessComic_NormError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	comicInfo := XKCDInfo{
		ID:         1,
		Title:      "Test",
		Alt:        "Alt",
		Transcript: "Transcript",
		SafeTitle:  "Safe",
	}

	mockXKCD.EXPECT().Get(gomock.Any(), 1).Return(comicInfo, nil)
	mockWords.EXPECT().Norm(gomock.Any(), gomock.Any()).Return(nil, errors.New("norm error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.processComic(context.Background(), 1)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to normalize words")
}
func TestService_Update_ProcessComic_NotFound_SaveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(2, nil)
	mockDB.EXPECT().IDsSorted(gomock.Any()).Return([]int{1}, nil)

	mockXKCD.EXPECT().Get(gomock.Any(), 2).Return(XKCDInfo{}, ErrNotFound)

	mockDB.EXPECT().Save(gomock.Any(), gomock.Any()).Return(errors.New("save error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Update(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "update completed with 1 errors")
	assert.Contains(t, err.Error(), "failed to process comic 2")
}

func TestService_Update_ProcessComic_SaveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	comicInfo := XKCDInfo{
		ID:         2,
		URL:        "https://xkcd.com/2",
		Title:      "Test",
		Alt:        "Alt",
		Transcript: "Transcript",
		SafeTitle:  "Safe",
	}

	mockXKCD.EXPECT().LastID(gomock.Any()).Return(2, nil)
	mockDB.EXPECT().IDsSorted(gomock.Any()).Return([]int{1}, nil)

	mockXKCD.EXPECT().Get(gomock.Any(), 2).Return(comicInfo, nil)
	mockWords.EXPECT().Norm(gomock.Any(), gomock.Any()).Return([]string{"word1"}, nil)

	mockDB.EXPECT().Save(gomock.Any(), gomock.Any()).Return(errors.New("save error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.Update(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "update completed with 1 errors")
	assert.Contains(t, err.Error(), "failed to process comic 2")
}

func TestService_SaveComic_DBError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockDB.EXPECT().Save(gomock.Any(), gomock.Any()).Return(errors.New("db save error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	info := XKCDInfo{
		ID:    1,
		URL:   "https://xkcd.com/1",
		Title: "Test",
	}
	err = service.saveComic(context.Background(), info, []string{"word1"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to save comic to database")
}

func TestService_SaveComicNotFound_DBError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDB := NewMockDB(ctrl)
	mockXKCD := NewMockXKCD(ctrl)
	mockWords := NewMockWords(ctrl)
	mockPublisher := NewMockEventPublisher(ctrl)

	mockDB.EXPECT().Save(gomock.Any(), gomock.Any()).Return(errors.New("db save error"))

	service, err := NewService(discardLogger(), mockDB, mockXKCD, mockWords, mockPublisher, 1)
	require.NoError(t, err)

	err = service.saveComicNotFound(context.Background(), 1)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to save comic to database")
}
