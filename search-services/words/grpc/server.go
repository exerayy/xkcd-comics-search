package grpc

import (
	"context"

	wordspb "github.com/exerayy/xkcd-comics-search/search-services/proto/words"
	"github.com/exerayy/xkcd-comics-search/search-services/words/words"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	wordspb.UnimplementedWordsServer
}

func (s *Server) Ping(_ context.Context, in *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *Server) Norm(ctx context.Context, in *wordspb.WordsRequest) (*wordspb.WordsReply, error) {
	phrase := in.GetPhrase()
	if phrase == "" {
		return &wordspb.WordsReply{}, nil
	}

	result, err := words.Norm(ctx, phrase)
	if err != nil {
		return nil, err
	}

	return &wordspb.WordsReply{
		Words: result,
	}, nil
}
