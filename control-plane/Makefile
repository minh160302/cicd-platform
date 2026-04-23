MIN_COVERAGE=80

build:
	go build .

test:
	go test ./...

filter-untest:
	sed '/internal\/api\/api.gen.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/infra\/git\/github.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/infra\/runner\/docker.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/infra\/runner\/docker_reusable.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/infra\/runner\/k8s.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/infra\/runner\/k8s_job.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/infra\/runner\/k8s_job_coarse.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/utils\/k8s.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/infra\/mq\/rabbitmq.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/infra\/cache\/redis.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/internal\/infra\/cache\/claim.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '\|internal/middleware/|d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out
	sed '/mock\.go/d' coverage.out > coverage.tmp && mv coverage.tmp coverage.out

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

generate:
	oapi-codegen --config ./oapi.api.yml openapi.yml
	oapi-codegen --config ./oapi.model.yml openapi.yml

all: clean build test lint
