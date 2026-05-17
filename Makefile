APP_NAME := thumbnail
VERSION := 1.0.0

.PHONY: all build clean release

all: build

build:
	go build -o $(APP_NAME) .

clean:
	rm -rf $(APP_NAME) $(APP_NAME)-* dist/

dist:
	mkdir -p dist

release: dist
	@echo "Building for Linux amd64..."
	GOOS=linux GOARCH=amd64 go build -o dist/$(APP_NAME)-linux-amd64 .

	@echo "Building for Linux arm64..."
	GOOS=linux GOARCH=arm64 go build -o dist/$(APP_NAME)-linux-arm64 .

	@echo "Building for macOS amd64..."
	GOOS=darwin GOARCH=amd64 go build -o dist/$(APP_NAME)-darwin-amd64 .

	@echo "Building for macOS arm64..."
	GOOS=darwin GOARCH=arm64 go build -o dist/$(APP_NAME)-darwin-arm64 .

	@echo "Building for Windows amd64..."
	GOOS=windows GOARCH=amd64 go build -o dist/$(APP_NAME)-windows-amd64.exe .

	@echo "Building for Windows arm64..."
	GOOS=windows GOARCH=arm64 go build -o dist/$(APP_NAME)-windows-arm64.exe .

	@echo "All builds completed successfully!"
	@ls -la dist/

release-linux: dist
	GOOS=linux GOARCH=amd64 go build -o dist/$(APP_NAME)-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build -o dist/$(APP_NAME)-linux-arm64 .
	@echo "Linux builds completed!"

release-macos: dist
	GOOS=darwin GOARCH=amd64 go build -o dist/$(APP_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o dist/$(APP_NAME)-darwin-arm64 .
	@echo "macOS builds completed!"

release-windows: dist
	GOOS=windows GOARCH=amd64 go build -o dist/$(APP_NAME)-windows-amd64.exe .
	GOOS=windows GOARCH=arm64 go build -o dist/$(APP_NAME)-windows-arm64.exe .
	@echo "Windows builds completed!"