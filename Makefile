.PHONY: swag run dev tidy help

## swag: Generate dokumentasi Swagger dari annotations
swag:
	swag init -g main.go --parseDependency --parseInternal

## run: Jalankan server Go
run:
	go run main.go

## dev: Generate Swagger docs lalu jalankan server
dev: swag run

## tidy: Sinkronisasi go.mod dan go.sum
tidy:
	go mod tidy

## build: Build binary executable
build:
	go build -o bin/golang-sample main.go

## help: Tampilkan daftar commands yang tersedia
help:
	@echo "Perintah yang tersedia:"
	@sed -n 's/^## //p' $(MAKEFILE_LIST)
