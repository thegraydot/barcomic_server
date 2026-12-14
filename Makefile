SHELL := /bin/bash

MODULE := github.com/thegraydot/barcomic
BINARY := barcomic

.PHONY: fmt fmt_check mod_check vet check_cross check_all vuln get_changelog test test_verbose test_coverage ci build install clean snapshot release_check

fmt:
	gofmt -w .

fmt_check:
	@test -z "$$(gofmt -l .)"

mod_check:
	go mod tidy && git diff --exit-code go.mod go.sum

vet:
	go vet ./...

check_cross:
	GOOS=windows go vet ./...
	GOOS=darwin go vet ./...

check_all: fmt_check mod_check vet check_cross

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

get_changelog:
	@tag="$(TAG)"; tag="$${tag#v}"; \
	if [[ -z "$$tag" ]]; then \
	  printf 'get_changelog: TAG is empty; pass TAG=v1.0.0\n' >&2; \
	  exit 1; \
	fi; \
	notes="$$(awk -v tag="$$tag" ' \
	  /^## / { if (found) exit; if (index($$0,"## "tag" ")==1 || $$0=="## "tag) found=1; next } \
	  found { lines[n++]=$$0 } \
	  END { \
	    s=0; while (s<n && lines[s]~/^[[:space:]]*$$/) s++; \
	    e=n-1; while (e>=s && lines[e]~/^[[:space:]]*$$/) e--; \
	    for (i=s;i<=e;i++) print lines[i] \
	  }' CHANGELOG.md)"; \
	if [[ -z "$$notes" ]]; then \
	  printf 'get_changelog: no CHANGELOG entry for %s\n' "$$tag" >&2; \
	  exit 1; \
	fi; \
	printf '%s\n' "$$notes"

test:
	go test -race -count=1 ./...

test_verbose:
	go test -race -count=1 -v ./...

test_coverage:
	go test -race -count=1 -coverpkg=./internal/... -coverprofile=coverage.out ./...

ci: check_all test

build:
	go build -ldflags="-s -w -X $(MODULE)/cmd.Version=dev" -o bin/$(BINARY) .

install:
	go install -ldflags="-s -w -X $(MODULE)/cmd.Version=dev" .

clean:
	rm -rf bin/ dist/ install.sh install.ps1 checksums.txt checksums.txt.sigstore.json

snapshot:
	goreleaser build --snapshot --clean

release_check:
	goreleaser check
