COVERAGE_FILE ?= coverage.out

fmt:
	go fmt ./...

vet:
	go vet ./...

lint:
	golangci-lint run -j8 --fix

format: fmt vet lint

test:
	go test --race -count=1 -coverprofile='$(COVERAGE_FILE)' ./...
	go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'
