package grpc

import (
	"context"
	"errors"
	"testing"

	searchpb "github.com/exerayy/xkcd-comics-search/search-services/proto/search"
	"github.com/exerayy/xkcd-comics-search/search-services/search/core"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestSearchNewServer(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockSearcher(ctrl)
	server := NewServer(mockService)

	assert.NotNil(t, server)
	assert.Equal(t, mockService, server.service)
}

func TestSearchServer_Ping(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockSearcher(ctrl)
	server := NewServer(mockService)

	resp, err := server.Ping(context.Background(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.IsType(t, &emptypb.Empty{}, resp)
}

func TestServer_Search_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	comics := []core.Comic{
		{
			ID:       1,
			ImageURL: "http://example.com/spider.jpg",
		},
	}

	mockService := core.NewMockSearcher(ctrl)
	mockService.EXPECT().
		Search(context.Background(), "spider", int64(10)).
		Return(comics, nil)

	server := NewServer(mockService)

	req := &searchpb.SearchRequest{
		Phrase: "spider",
		Limit:  10,
	}

	resp, err := server.Search(context.Background(), req)

	require.NoError(t, err)
	assert.Len(t, resp.Comics, 1)
	assert.Equal(t, int64(1), resp.Comics[0].Id)
	assert.Equal(t, "http://example.com/spider.jpg", resp.Comics[0].ImgUrl)
}

func TestServer_Search_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	someErr := errors.New("search error")

	mockService := core.NewMockSearcher(ctrl)
	mockService.EXPECT().
		Search(context.Background(), "test", int64(10)).
		Return(nil, someErr)

	server := NewServer(mockService)

	req := &searchpb.SearchRequest{
		Phrase: "test",
		Limit:  10,
	}

	resp, err := server.Search(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
	assert.Contains(t, st.Message(), "search error")
}

func TestServer_ISearch_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	comics := []core.Comic{
		{
			ID:       2,
			ImageURL: "http://example.com/batman.jpg",
		},
	}

	mockService := core.NewMockSearcher(ctrl)
	mockService.EXPECT().
		ISearch(context.Background(), "batman", int64(5)).
		Return(comics, nil)

	server := NewServer(mockService)

	req := &searchpb.SearchRequest{
		Phrase: "batman",
		Limit:  5,
	}

	resp, err := server.ISearch(context.Background(), req)

	require.NoError(t, err)
	assert.Len(t, resp.Comics, 1)
	assert.Equal(t, int64(2), resp.Comics[0].Id)
	assert.Equal(t, "http://example.com/batman.jpg", resp.Comics[0].ImgUrl)
}

func TestServer_ISearch_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	someErr := errors.New("index search error")

	mockService := core.NewMockSearcher(ctrl)
	mockService.EXPECT().
		ISearch(context.Background(), "test", int64(10)).
		Return(nil, someErr)

	server := NewServer(mockService)

	req := &searchpb.SearchRequest{
		Phrase: "test",
		Limit:  10,
	}

	resp, err := server.ISearch(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
	assert.Contains(t, st.Message(), "index search error")
}
