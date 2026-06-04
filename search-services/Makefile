lint: protolint golint

protobuf:
	protoc --go_out=. --go_opt=paths=source_relative \
               --go-grpc_out=. --go-grpc_opt=paths=source_relative \
               proto/words/words.proto \
               proto/update/update.proto \
               proto/search/search.proto \
               proto/auth/auth.proto

protolint:
	protolint .

golint:
	golangci-lint run -E gocritic -v ./...

test:
	CGO_ENABLED=1 go test -race -coverprofile cover.out \
		$(shell go list ./... | egrep -v 'github.com/exerayy/xkcd-comics-search/search-services/(proto|api$$|update$$|words$$|search$$)')
	go tool cover -html cover.out -o cover.html

swagger:
	swag init -g api/main.go --parseDependency --parseInternal -o ./api/docs --outputTypes go

generate-mocks:
	@mockgen -destination=proto/words/mocks/mock.go -package=mock -source=proto/words/words_grpc.pb.go WordsClient
	@mockgen -destination=proto/update/mocks/mock.go -package=mock -source=proto/update/update_grpc.pb.go UpdateClient
	@mockgen -destination=proto/search/mocks/mock.go -package=mock -source=proto/search/search_grpc.pb.go SearchClient
	@mockgen -destination=proto/auth/mocks/mock.go -package=mock -source=proto/auth/auth_grpc.pb.go AuthServiceClient
	@echo "Finding and running mockgen generates..."
	@grep -rl "//go:generate mockgen" . --include="*.go" | \
		while read file; do \
			dir=$$(dirname "$$file"); \
			echo "Processing: $$dir"; \
			cd $$dir && go generate; \
			cd - > /dev/null; \
		done