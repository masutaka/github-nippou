NAME := github-nippou
SRCS := go.mod go.sum $(shell find . -type f ! -path ./statik/statik.go -name '*.go' ! -name '*_test.go')
CONFIGS := $(wildcard config/*)
VERSION := v$(shell grep 'const Version ' lib/version.go | sed -E 's/.*"(.+)"$$/\1/')
PACKAGES := $(shell go list ./...)

ifeq (Windows_NT, $(OS))
NAME := $(NAME).exe
endif

all: $(NAME)

# Install dependencies for development
.PHONY: deps
deps:
	go mod download

# Build binary
$(NAME): statik/statik.go $(SRCS)
	go build -o $(NAME)

statik/statik.go: $(CONFIGS)
	go generate

# Install binary to $GOPATH/bin
.PHONY: install
install:
	go install

# Clean binary
.PHONY: clean
clean:
	$(RM) $(NAME)

# Test for development
.PHONY: test
test: statik/statik.go
	go test -v $(PACKAGES)

# Test for CI
.PHONY: test-all
test-all: deps-test-all vet lint test

.PHONY: deps-test-all
deps-test-all: statik/statik.go
	go mod download

.PHONY: vet
vet:
	go vet $(PACKAGES)

.PHONY: lint
lint:
	echo $(PACKAGES) | xargs -n1 go tool golint -set_exit_status

# Generate binary archives for release check on local machine
.PHONY: dist
dist: CREDITS
	goreleaser release --snapshot --clean

# Release binary archives to GitHub
.PHONY: release
release: release-check CREDITS
	goreleaser --clean

.PHONY: release-check
release-check:
	goreleaser check

# Bundle the licenses of dependencies into release archives
CREDITS: go.sum
	go tool gocredits -w .
