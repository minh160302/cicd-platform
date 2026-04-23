MIN_COVERAGE=80

build:
	go build -o ~/go/bin/cicd

test:
	go test ./...


filter-untest:
	sed '/cmd\/root.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/github\/github.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out

coverage:
	go test -tags=test -coverprofile=coverage.out ./...
	make filter-untest
	go tool cover -func=coverage.out
	@COVERAGE=$$(go tool cover -func=coverage.out | grep total | awk '{print $$3}' | sed 's/%//'); \
	echo "Total coverage: $$COVERAGE%"; \
	if awk "BEGIN {exit !($$COVERAGE < $(MIN_COVERAGE))}"; then \
		echo "\033[31mCoverage is below $(MIN_COVERAGE)%!\033[0m"; \
		exit 1; \
	fi; \
	echo "\033[32mCoverage meets minimum threshold.\033[0m"

coverage-html:
	go test -tags=test -coverprofile=coverage.out ./...
	make filter-untest
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run

fix:
	golangci-lint run --fix

clean:
	go clean -cache

run:
	go run .

install:
	make build && go install

all: clean build test lint
