#!/bin/bash
set -o pipefail

# 定义最大循环次数
MAX_RUNS=1
SUCCESS_EXIT=0

run_step() {
    local name="$1"
    shift
    echo "=== ${name} ==="
    "$@" 2>&1 | tee -a stdout.txt
    local status=${PIPESTATUS[0]}
    if [ "$status" -ne "$SUCCESS_EXIT" ]; then
        echo "${name} failed at iteration $i. Stopping further execution."
        exit "$status"
    fi
}

# C风格for循环（更清晰的计数器控制）
for ((i=1; i<=MAX_RUNS; i++)); do
    echo "Running test iteration: $i/$MAX_RUNS"
    : > stdout.txt

    # Go 测试
    run_step "Go tests" go test -count=1 -timeout 300s -gcflags="all=-l -N" ./...

    # Zig 测试
    run_step "Zig tests" zig build test
    run_step "Zig compile all" zig build check-all
done

echo "All $MAX_RUNS tests completed successfully."
exit 0
