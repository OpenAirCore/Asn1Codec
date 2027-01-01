#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Go 验证
go test -count=1 ./...
go vet ./...
go test -race ./runtime/goruntime ./utils/go/ngaputils ./generator ./test/go/...

# Zig 验证
zig build test
zig build check-all

# 生成一致性验证
python3 tools/regenerate.py --check
