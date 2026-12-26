#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/integration-timeout.sh"

cd "$(git rev-parse --show-toplevel)"

artifact_dir="${DCBUILD_ARTIFACT_DIR:-artifacts/docker-compose-integration}"
mkdir -p "${artifact_dir}"

export DCBUILD_ARTIFACT_DIR="${artifact_dir}"
go test -timeout "$integration_test_timeout" -v -tags docker_integration ./pkg/host/dockercompose -count=1
