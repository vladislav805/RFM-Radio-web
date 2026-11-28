.PHONY: build-debug build-release test

build-debug:
	go build -gcflags='all=-N -l' -o build/debug/rfm-web .

build-release:
	CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o build/release/rfm-web .

test:
	go test ./...
