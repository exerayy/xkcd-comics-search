package grpc

import (
	"context"
	"errors"
	"testing"

	updatepb "github.com/exerayy/xkcd-comics-search/search-services/proto/update"
	"github.com/exerayy/xkcd-comics-search/search-services/update/core"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestNewServer(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockUpdater(ctrl)
	server := NewServer(mockService)

	assert.NotNil(t, server)
	assert.Equal(t, mockService, server.service)
}

func TestServer_Ping(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockUpdater(ctrl)
	server := NewServer(mockService)

	resp, err := server.Ping(context.Background(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.IsType(t, &emptypb.Empty{}, resp)
}

func TestServer_Status(t *testing.T) {
	tests := []struct {
		name          string
		serviceStatus core.ServiceStatus
		expectedCode  updatepb.Status
	}{
		{
			name:          "idle",
			serviceStatus: core.StatusIdle,
			expectedCode:  updatepb.Status_STATUS_IDLE,
		},
		{
			name:          "running",
			serviceStatus: core.StatusRunning,
			expectedCode:  updatepb.Status_STATUS_RUNNING,
		},
		{
			name:          "unknown status",
			serviceStatus: core.ServiceStatus("no exist status"),
			expectedCode:  updatepb.Status_STATUS_UNSPECIFIED,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := core.NewMockUpdater(ctrl)
			mockService.EXPECT().
				Status(context.Background()).
				Return(tt.serviceStatus)

			server := NewServer(mockService)
			resp, err := server.Status(context.Background(), &emptypb.Empty{})

			require.NoError(t, err)
			assert.Equal(t, tt.expectedCode, resp.Status)
		})
	}
}

func TestServer_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockUpdater(ctrl)
	mockService.EXPECT().Update(context.Background()).Return(nil)

	server := NewServer(mockService)

	resp, err := server.Update(context.Background(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.IsType(t, &emptypb.Empty{}, resp)
}

func TestServer_Update_AlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockUpdater(ctrl)
	mockService.EXPECT().Update(context.Background()).Return(core.ErrAlreadyExists)

	server := NewServer(mockService)

	resp, err := server.Update(context.Background(), &emptypb.Empty{})

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.AlreadyExists, st.Code())
	assert.Equal(t, "update is already running", st.Message())
}

func TestServer_Update_Internal(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	someErr := errors.New("some internal error")

	mockService := core.NewMockUpdater(ctrl)
	mockService.EXPECT().Update(context.Background()).Return(someErr)

	server := NewServer(mockService)

	resp, err := server.Update(context.Background(), &emptypb.Empty{})

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
	assert.Contains(t, st.Message(), "some internal error")
}

func TestServer_Stats_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	serviceStats := core.ServiceStats{
		DBStats: core.DBStats{
			WordsTotal:    100,
			WordsUnique:   50,
			ComicsFetched: 10,
		},
		ComicsTotal: 20,
	}

	mockService := core.NewMockUpdater(ctrl)
	mockService.EXPECT().Stats(context.Background()).Return(serviceStats, nil)

	server := NewServer(mockService)

	resp, err := server.Stats(context.Background(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.Equal(t, int64(100), resp.WordsTotal)
	assert.Equal(t, int64(50), resp.WordsUnique)
	assert.Equal(t, int64(10), resp.ComicsFetched)
	assert.Equal(t, int64(20), resp.ComicsTotal)
}

func TestServer_Stats_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	someErr := errors.New("stats error")

	mockService := core.NewMockUpdater(ctrl)
	mockService.EXPECT().Stats(context.Background()).Return(core.ServiceStats{}, someErr)

	server := NewServer(mockService)

	resp, err := server.Stats(context.Background(), &emptypb.Empty{})

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
	assert.Contains(t, st.Message(), "stats error")
}

func TestServer_Drop_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockUpdater(ctrl)
	mockService.EXPECT().Drop(context.Background()).Return(nil)

	server := NewServer(mockService)

	resp, err := server.Drop(context.Background(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.IsType(t, &emptypb.Empty{}, resp)
}

func TestServer_Drop_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	someErr := errors.New("drop error")

	mockService := core.NewMockUpdater(ctrl)
	mockService.EXPECT().Drop(context.Background()).Return(someErr)

	server := NewServer(mockService)

	resp, err := server.Drop(context.Background(), &emptypb.Empty{})

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
	assert.Contains(t, st.Message(), "drop error")
}
