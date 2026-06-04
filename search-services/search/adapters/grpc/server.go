package grpc

import (
	"context"

	searchpb "github.com/exerayy/xkcd-comics-search/search-services/proto/search"
	"github.com/exerayy/xkcd-comics-search/search-services/search/core"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func NewServer(service core.Searcher) *Server {
	return &Server{service: service}
}

type Server struct {
	searchpb.UnimplementedSearchServer
	service core.Searcher
}

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// Search выполняет поиск комиксов по фразе
// Параметр limit определяет максимальное количество возвращаемых результатов
// Если limit = -1, будут возвращены все найденные комиксы
func (s *Server) Search(ctx context.Context, in *searchpb.SearchRequest) (*searchpb.SearchResponse, error) {
	comics, err := s.service.Search(ctx, in.Phrase, in.Limit)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return buildSearchResponse(comics), nil
}

// ISearch выполняет поиск комиксов по фразе используя индекс
// Параметр limit определяет максимальное количество возвращаемых результатов
// Если limit = -1, будут возвращены все найденные комиксы
func (s *Server) ISearch(ctx context.Context, in *searchpb.SearchRequest) (*searchpb.SearchResponse, error) {
	comics, err := s.service.ISearch(ctx, in.Phrase, in.Limit)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return buildSearchResponse(comics), nil
}

func buildSearchResponse(comics []core.Comic) *searchpb.SearchResponse {
	comicsResponse := make([]*searchpb.Comic, len(comics))
	for i, comic := range comics {
		comicsResponse[i] = &searchpb.Comic{
			Id:     comic.ID,
			ImgUrl: comic.ImageURL,
			Url:    comic.URL,
			Date:   timestamppb.New(comic.Date),
		}
	}
	return &searchpb.SearchResponse{
		Comics: comicsResponse,
	}
}

// AddToFavorites добавляет комикс в избранное пользователя
func (s *Server) AddToFavorites(ctx context.Context, req *searchpb.FavoriteRequest) (*emptypb.Empty, error) {
	if req.UserName == "" {
		return nil, status.Error(codes.InvalidArgument, "user_name cannot be empty")
	}

	if req.ComicId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "comic_id must be positive")
	}

	err := s.service.AddToFavorites(ctx, req.UserName, req.ComicId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

// RemoveFromFavorites удаляет комикс из избранного пользователя
func (s *Server) RemoveFromFavorites(ctx context.Context, req *searchpb.FavoriteRequest) (*emptypb.Empty, error) {
	if req.UserName == "" {
		return nil, status.Error(codes.InvalidArgument, "user_name cannot be empty")
	}

	if req.ComicId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "comic_id must be positive")
	}

	err := s.service.RemoveFromFavorites(ctx, req.UserName, req.ComicId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &emptypb.Empty{}, nil
}

// GetFavorites возвращает все избранные комиксы пользователя
func (s *Server) GetFavorites(ctx context.Context, req *searchpb.GetFavoritesRequest) (*searchpb.FavoritesResponse, error) {
	if req.UserName == "" {
		return nil, status.Error(codes.InvalidArgument, "user_name cannot be empty")
	}

	comics, err := s.service.GetFavorites(ctx, req.UserName)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	comicsResponse := make([]*searchpb.Comic, len(comics))
	for i, comic := range comics {
		comicsResponse[i] = &searchpb.Comic{
			Id:     comic.ID,
			ImgUrl: comic.ImageURL,
			Url:    comic.URL,
			Date:   timestamppb.New(comic.Date),
		}
	}

	return &searchpb.FavoritesResponse{
		Comics: comicsResponse,
	}, nil
}
