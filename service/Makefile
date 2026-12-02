OPENAPI_SRC := ../docs/modules/ROOT/attachments/openapi.yaml
OPENAPI_EMBED := internal/apidocs/openapi.yaml

cicd: build
	rm wacky-tracky-server

$(OPENAPI_EMBED): $(OPENAPI_SRC)
	cp $(OPENAPI_SRC) $(OPENAPI_EMBED)

build: $(OPENAPI_EMBED)
	go build

test: $(OPENAPI_EMBED)
	go test ./...

test-race: $(OPENAPI_EMBED)
	go test -race -count=1 ./...

codestyle:
	go fmt ./...
	go vet ./...
	gofmt -w .
	go mod tidy
	golangci-lint run ./...
