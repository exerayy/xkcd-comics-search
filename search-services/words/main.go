package main

import (
	"flag"
	"log"
	"net"

	wordspb "github.com/exerayy/xkcd-comics-search/search-services/proto/words"
	"github.com/exerayy/xkcd-comics-search/search-services/words/config"
	server "github.com/exerayy/xkcd-comics-search/search-services/words/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	maxPhraseLen = 20000
	grpcOverhead = 3
	maxMsgSize   = maxPhraseLen + grpcOverhead
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "", "server configuration file")
	flag.Parse()

	cfg := config.MustLoad(configPath)

	listener, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer(
		grpc.MaxRecvMsgSize(maxMsgSize),
	)

	wordspb.RegisterWordsServer(s, &server.Server{})
	reflection.Register(s)

	log.Printf("Server starting on %s", cfg.Address)
	if err = s.Serve(listener); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
