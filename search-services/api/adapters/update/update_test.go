package update

import (
	"context"
	"testing"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
	updatepb "github.com/exerayy/xkcd-comics-search/search-services/proto/update"
	mock "github.com/exerayy/xkcd-comics-search/search-services/proto/update/mocks"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestClient_Ping(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(*mock.MockUpdateClient)
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Ping(context.Background(), &emptypb.Empty{}).
					Return(&emptypb.Empty{}, nil)
			},
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *mock.MockUpdateClient) {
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

			mockClient := mock.NewMockUpdateClient(ctrl)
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

func TestClient_Status(t *testing.T) {
	tests := []struct {
		name       string
		mockSetup  func(*mock.MockUpdateClient)
		wantStatus core.UpdateStatus
		wantErr    bool
	}{
		{
			name: "Success_Idle",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Status(context.Background(), &emptypb.Empty{}).
					Return(&updatepb.StatusReply{Status: updatepb.Status_STATUS_IDLE}, nil)
			},
			wantStatus: core.StatusUpdateIdle,
			wantErr:    false,
		},
		{
			name: "Success_Running",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Status(context.Background(), &emptypb.Empty{}).
					Return(&updatepb.StatusReply{Status: updatepb.Status_STATUS_RUNNING}, nil)
			},
			wantStatus: core.StatusUpdateRunning,
			wantErr:    false,
		},
		{
			name: "Success_Unknown",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Status(context.Background(), &emptypb.Empty{}).
					Return(&updatepb.StatusReply{Status: updatepb.Status_STATUS_UNSPECIFIED}, nil)
			},
			wantStatus: core.StatusUpdateUnknown,
			wantErr:    false,
		},
		{
			name: "Error",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Status(context.Background(), &emptypb.Empty{}).
					Return(nil, assert.AnError)
			},
			wantStatus: core.StatusUpdateUnknown,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockUpdateClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			status, err := client.Status(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantStatus, status)
		})
	}
}

func TestClient_Stats(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(*mock.MockUpdateClient)
		wantStats core.UpdateStats
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Stats(context.Background(), &emptypb.Empty{}).
					Return(&updatepb.StatsReply{
						WordsTotal:    1000,
						WordsUnique:   500,
						ComicsFetched: 100,
						ComicsTotal:   200,
					}, nil)
			},
			wantStats: core.UpdateStats{
				WordsTotal:    1000,
				WordsUnique:   500,
				ComicsFetched: 100,
				ComicsTotal:   200,
			},
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Stats(context.Background(), &emptypb.Empty{}).
					Return(nil, assert.AnError)
			},
			wantStats: core.UpdateStats{},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockUpdateClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			stats, err := client.Stats(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantStats, stats)
		})
	}
}

func TestClient_Update(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(*mock.MockUpdateClient)
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Update(context.Background(), &emptypb.Empty{}).
					Return(&emptypb.Empty{}, nil)
			},
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Update(context.Background(), &emptypb.Empty{}).
					Return(nil, assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockUpdateClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			err := client.Update(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestClient_Drop(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(*mock.MockUpdateClient)
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Drop(context.Background(), &emptypb.Empty{}).
					Return(&emptypb.Empty{}, nil)
			},
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *mock.MockUpdateClient) {
				m.EXPECT().
					Drop(context.Background(), &emptypb.Empty{}).
					Return(nil, assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockUpdateClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			err := client.Drop(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
