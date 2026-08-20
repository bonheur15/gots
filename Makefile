.PHONY: test test-race vet fuzz conformance performance deps check

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

fuzz:
	go test ./internal/syntax/scanner -run=^$$ -fuzz=Fuzz -fuzztime=10s

conformance:
	go test ./test/conformance/...

performance:
	go test ./test/performance/ -bench=. -benchmem

deps:
	go run ./tools/dependencycheck

check:
	gofmt -w $$(find . -name '*.go' -not -path './.git/*')
	go test ./...
	go vet ./...
	go test -race ./...
	go run ./tools/dependencycheck
	git rev-parse --is-inside-work-tree >/dev/null 2>&1 && git diff --check || true
