package words

import (
	"context"
	"testing"

	wordspb "github.com/exerayy/xkcd-comics-search/search-services/proto/words"
	mock "github.com/exerayy/xkcd-comics-search/search-services/proto/words/mocks"
	"github.com/exerayy/xkcd-comics-search/search-services/update/core"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Norm_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWordsClient := mock.NewMockWordsClient(ctrl)

	phrase := "test testing"
	expectedWords := []string{"test"}
	mockWordsClient.EXPECT().
		Norm(context.Background(), &wordspb.WordsRequest{Phrase: phrase}).
		Return(&wordspb.WordsReply{Words: expectedWords}, nil)

	client := &Client{
		client: mockWordsClient,
	}

	words, err := client.Norm(context.Background(), phrase)

	require.NoError(t, err)
	assert.Equal(t, expectedWords, words)
}

func TestClient_Norm_EmptyPhrase(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWordsClient := mock.NewMockWordsClient(ctrl)

	client := &Client{
		client: mockWordsClient,
	}

	words, err := client.Norm(context.Background(), "")

	assert.Error(t, err)
	assert.Nil(t, words)
	assert.ErrorIs(t, err, core.ErrBadArguments)
}

func TestClient_Ping_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockWordsClient := mock.NewMockWordsClient(ctrl)

	mockWordsClient.EXPECT().
		Ping(context.Background(), gomock.Any()).
		Return(nil, nil)

	client := &Client{
		client: mockWordsClient,
	}

	err := client.Ping(context.Background())

	assert.NoError(t, err)
}
