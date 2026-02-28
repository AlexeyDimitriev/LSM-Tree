TARGET ?= bis

.PHONY: build
build:
	@echo "Выполняется go build для таргета ${TARGET}"
	@mkdir -p .bin
	@go build -o ./bin/${TARGET} ./cmd/${TARGET}

.PHONY: test
test:
	go clean -testcache
	go test -v ./...

.PHONY: bench
bench:
	go test ./... -bench=. -benchmem
