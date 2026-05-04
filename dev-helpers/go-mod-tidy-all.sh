#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
SERVICES_FILE="${SCRIPT_DIR}/go-services.txt"

if [[ ! -f "${SERVICES_FILE}" ]]; then
  echo "Error: services list not found: ${SERVICES_FILE}" >&2
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "Error: 'go' command is not available in PATH" >&2
  exit 1
fi

while IFS= read -r raw_path || [[ -n "${raw_path}" ]]; do
  # Skip empty lines and comments.
  path="${raw_path%%#*}"
  path="${path%"${path##*[![:space:]]}"}"
  path="${path#"${path%%[![:space:]]*}"}"

  [[ -z "${path}" ]] && continue

  target_dir="${REPO_ROOT}/${path}"

  if [[ ! -d "${target_dir}" ]]; then
    echo "Skip: directory not found: ${path}"
    continue
  fi

  if [[ ! -f "${target_dir}/go.mod" ]]; then
    echo "Skip: go.mod not found in ${path}"
    continue
  fi

  echo "==> Running go mod tidy in: ${path}"
  (
    cd "${target_dir}"
    go mod tidy
  )
  echo "OK: ${path}"
done < "${SERVICES_FILE}"

echo "Done: go mod tidy completed for all configured services."
