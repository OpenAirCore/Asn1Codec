.PHONY: generate test test-zig check-generated verify fuzz bench

generate:
	./generate.sh

test:
	@go test ./...

test-zig:
	zig build test

check-generated:
	python3 tools/regenerate.py --check

verify:
	bash tools/verify.sh

fuzz:
	go test ./runtime/goruntime -run '^$$' -fuzz '^FuzzPrimitiveDecode$$' -fuzztime=30s -parallel=4
	go test ./test/go/ngap -run '^$$' -fuzz '^FuzzNgapDecode$$' -fuzztime=30s -parallel=4

bench:
	go test ./runtime/goruntime ./test/go/ngap -run '^$$' -bench . -benchmem -count=3
