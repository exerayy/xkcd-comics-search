package search

import (
	"context"
	"log/slog"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
	searchpb "github.com/exerayy/xkcd-comics-search/search-services/proto/search"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Client struct {
	log    *slog.Logger
	client searchpb.SearchClient
}

func NewClient(address string, log *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{
		client: searchpb.NewSearchClient(conn),
		log:    log,
	}, nil
}

func (c Client) Ping(ctx context.Context) error {
	_, err := c.client.Ping(ctx, &emptypb.Empty{})
	return err
}

func (c Client) Search(ctx context.Context, phrase string, limit int64) ([]core.Comics, error) {
	res, err := c.client.Search(ctx, &searchpb.SearchRequest{Phrase: phrase, Limit: limit})
	if err != nil {
		return nil, err
	}

	return convertComicsResponse(res.Comics), err
}

func (c Client) SearchIndex(ctx context.Context, phrase string, limit int64) ([]core.Comics, error) {
	res, err := c.client.ISearch(ctx, &searchpb.SearchRequest{Phrase: phrase, Limit: limit})
	if err != nil {
		return nil, err
	}

	return convertComicsResponse(res.Comics), err
}

func convertComicsResponse(comics []*searchpb.Comic) []core.Comics {
	result := make([]core.Comics, len(comics))
	for i, comic := range comics {
		result[i] = core.Comics{
			ID:       comic.Id,
			ImageURL: comic.ImgUrl,
			PageURL:  comic.Url,
			Date:     comic.Date.AsTime(),
		}
	}

	return result
}

// AddToFavorites добавляет комикс в избранное пользователя
func (c Client) AddToFavorites(ctx context.Context, userName string, comicID int64) error {
	_, err := c.client.AddToFavorites(ctx, &searchpb.FavoriteRequest{
		UserName: userName,
		ComicId:  comicID,
	})
	return err
}

// RemoveFromFavorites удаляет комикс из избранного пользователя
func (c Client) RemoveFromFavorites(ctx context.Context, userName string, comicID int64) error {
	_, err := c.client.RemoveFromFavorites(ctx, &searchpb.FavoriteRequest{
		UserName: userName,
		ComicId:  comicID,
	})
	return err
}

// GetFavorites возвращает все избранные комиксы пользователя
func (c Client) GetFavorites(ctx context.Context, userName string) ([]core.Comics, error) {
	res, err := c.client.GetFavorites(ctx, &searchpb.GetFavoritesRequest{
		UserName: userName,
	})
	if err != nil {
		return nil, err
	}

	return convertComicsResponse(res.Comics), err
}
