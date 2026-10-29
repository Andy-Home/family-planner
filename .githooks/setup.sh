#!/usr/bin/env bash
set -e

GIT_ROOT=$(git rev-parse --show-toplevel)
cd "$GIT_ROOT"

# 指向项目内的 .githooks
git config core.hooksPath .githooks
chmod +x .githooks/pre-commit

echo "✅ Git hooks 已启用（core.hooksPath = .githooks）"
echo "   每次 git commit 会自动检查前后端改动"
echo "   如需临时跳过：git commit --no-verify"