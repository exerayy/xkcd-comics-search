package search

import (
	"context"
	"testing"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
	searchpb "github.com/exerayy/xkcd-comics-search/search-services/proto/search"
	mock "github.com/exerayy/xkcd-comics-search/search-services/proto/search/mocks"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestClient_Ping(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(*mock.MockSearchClient)
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *mock.MockSearchClient) {
				m.EXPECT().
					Ping(context.Background(), &emptypb.Empty{}).
					Return(&emptypb.Empty{}, nil)
			},
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *mock.MockSearchClient) {
				m.EXPECT().
					Ping(context.Background(), &emptypb.Empty{}).
					Return(nil, assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockSearchClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			err := client.Ping(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestClient_Search(t *testing.T) {
	tests := []struct {
		name       string
		phrase     string
		limit      int64
		mockSetup  func(*mock.MockSearchClient)
		wantComics []core.Comics
		wantErr    bool
	}{
		{
			name:   "Success",
			phrase: "test phrase",
			limit:  10,
			mockSetup: func(m *mock.MockSearchClient) {
				m.EXPECT().
					Search(context.Background(), &searchpb.SearchRequest{
						Phrase: "test phrase",
						Limit:  10,
					}).
					Return(&searchpb.SearchResponse{
						Comics: []*searchpb.Comic{
							{Id: 1, ImgUrl: "http://example.com/1.jpg"},
							{Id: 2, ImgUrl: "http://example.com/2.jpg"},
						},
					}, nil)
			},
			wantComics: []core.Comics{
				{ID: 1, ImageURL: "http://example.com/1.jpg"},
				{ID: 2, ImageURL: "http://example.com/2.jpg"},
			},
			wantErr: false,
		},
		{
			name:   "Success_EmptyResult",
			phrase: "nonexistent",
			limit:  5,
			mockSetup: func(m *mock.MockSearchClient) {
				m.EXPECT().
					Search(context.Background(), &searchpb.SearchRequest{
						Phrase: "nonexistent",
						Limit:  5,
					}).
					Return(&searchpb.SearchResponse{Comics: []*searchpb.Comic{}}, nil)
			},
			wantComics: []core.Comics{},
			wantErr:    false,
		},
		{
			name:   "Error",
			phrase: "test",
			limit:  10,
			mockSetup: func(m *mock.MockSearchClient) {
				m.EXPECT().
					Search(context.Background(), &searchpb.SearchRequest{
						Phrase: "test",
						Limit:  10,
					}).
					Return(nil, assert.AnError)
			},
			wantComics: nil,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockSearchClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			comics, err := client.Search(context.Background(), tt.phrase, tt.limit)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, comics)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantComics, comics)
			}
		})
	}
}

func TestClient_SearchIndex(t *testing.T) {
	tests := []struct {
		name       string
		phrase     string
		limit      int64
		mockSetup  func(*mock.MockSearchClient)
		wantComics []core.Comics
		wantErr    bool
	}{
		{
			name:   "Success",
			phrase: "indexed phrase",
			limit:  20,
			mockSetup: func(m *mock.MockSearchClient) {
				m.EXPECT().
					ISearch(context.Background(), &searchpb.SearchRequest{
						Phrase: "indexed phrase",
						Limit:  20,
					}).
					Return(&searchpb.SearchResponse{
						Comics: []*searchpb.Comic{
							{Id: 3, ImgUrl: "http://example.com/3.jpg"},
						},
					}, nil)
			},
			wantComics: []core.Comics{
				{ID: 3, ImageURL: "http://example.com/3.jpg"},
			},
			wantErr: false,
		},
		{
			name:   "Success_EmptyResult",
			phrase: "not found",
			limit:  10,
			mockSetup: func(m *mock.MockSearchClient) {
				m.EXPECT().
					ISearch(context.Background(), &searchpb.SearchRequest{
						Phrase: "not found",
						Limit:  10,
					}).
					Return(&searchpb.SearchResponse{Comics: []*searchpb.Comic{}}, nil)
			},
			wantComics: []core.Comics{},
			wantErr:    false,
		},
		{
			name:   "Error",
			phrase: "error case",
			limit:  5,
			mockSetup: func(m *mock.MockSearchClient) {
				m.EXPECT().
					ISearch(context.Background(), &searchpb.SearchRequest{
						Phrase: "error case",
						Limit:  5,
					}).
					Return(nil, assert.AnError)
			},
			wantComics: nil,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockSearchClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			comics, err := client.SearchIndex(context.Background(), tt.phrase, tt.limit)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, comics)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantComics, comics)
			}
		})
	}
}
