package grpc

import (
	"context"
	"testing"

	wordspb "github.com/exerayy/xkcd-comics-search/search-services/proto/words"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestServer_Norm(t *testing.T) {
	tests := []struct {
		name          string
		ctx           context.Context
		in            *wordspb.WordsRequest
		expectedWords []string
		expectError   bool
	}{
		{
			name: "Empty phrase",
			ctx:  context.Background(),
			in: &wordspb.WordsRequest{
				Phrase: "",
			},
			expectedWords: []string(nil),
			expectError:   false,
		},
		{
			name: "Valid phrase",
			ctx:  context.Background(),
			in: &wordspb.WordsRequest{
				Phrase: "testing tests tested",
			},
			expectedWords: []string{"test"},
			expectError:   false,
		},
		{
			name: "Context canceled",
			ctx:  canceledContext(),
			in: &wordspb.WordsRequest{
				Phrase: "testing tests tested",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Server{}

			resp, err := s.Norm(tt.ctx, tt.in)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, resp)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tt.expectedWords, resp.Words)
			}
		})
	}
}

func TestServer_Ping(t *testing.T) {
	s := &Server{}
	ctx := context.Background()

	resp, err := s.Ping(ctx, &emptypb.Empty{})

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.IsType(t, &emptypb.Empty{}, resp)
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}
