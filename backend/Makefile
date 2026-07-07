.PHONY: all run build clean

OUTDIR := bin

all: build
	@./bin/out

build: $(OUTDIR)
	@go mod tidy
	@go build -o $(OUTDIR)/out ./cmd/app.go

run:
	@go run ./cmd/app.go

clean:
	@rm -rf $(OUTDIR)