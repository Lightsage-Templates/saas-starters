#!/usr/bin/env bash
# Called by .github/workflows/ci.yml.
set -euo pipefail
bazel test --config=ci //...
