.PHONY: build clean

build:
	go build -o graphd ./cmd/graphd
	go build -o graphctl ./cmd/graphctl

clean:
	rm -f graphd graphctl
