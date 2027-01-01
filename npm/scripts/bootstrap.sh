#!/usr/bin/env sh
# Copyright (c) 2026 SnowdreamTech. All rights reserved.
# Licensed under the MIT License. See LICENSE file in the project root for full license information.
#
# One-time local bootstrap for npm packages:
#   1. Ensures interactive login to https://registry.npmjs.org
#   2. Publishes 0.0.1 placeholder packages for any package not yet on npm
#   3. Configures GitHub Actions OIDC Trusted Publishing via `npm trust github`
#
# Note: This must be run locally (cannot run in headless CI) because npm requires
# interactive 2FA for initial package creation and `npm trust` configuration.

set -eu

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
NPM_DIR="${PROJECT_ROOT}/npm"
REGISTRY="https://registry.npmjs.org"
WORKFLOW="goreleaser.yml"
REPO=""
ENV_NAME=""
PLACEHOLDER_VERSION="0.0.1"

while [ $# -gt 0 ]; do
  case "$1" in
  --repo)
    REPO="$2"
    shift 2
    ;;
  --workflow)
    WORKFLOW="$2"
    shift 2
    ;;
  --env)
    ENV_NAME="$2"
    shift 2
    ;;
  --version)
    PLACEHOLDER_VERSION="$2"
    shift 2
    ;;
  -h | --help)
    echo "Usage: $0 [--repo owner/repo] [--workflow goreleaser.yml] [--env internal] [--version 0.0.1]"
    exit 0
    ;;
  *)
    echo "Unknown argument: $1" >&2
    exit 1
    ;;
  esac
done

if [ -z "${REPO}" ]; then
  REMOTE_URL="$(git -C "${PROJECT_ROOT}" remote get-url origin 2>/dev/null || true)"
  REPO="$(printf '%s' "${REMOTE_URL}" | sed -E 's#^git@github\.com:##; s#^https?://github\.com/##; s#\.git$##')"
fi

if [ -z "${REPO}" ]; then
  echo "ERROR: could not detect GitHub repository from git remote; pass --repo owner/repo" >&2
  exit 1
fi

WORKFLOW_PATH="${PROJECT_ROOT}/.github/workflows/${WORKFLOW}"
if [ -z "${ENV_NAME}" ] && [ -f "${WORKFLOW_PATH}" ]; then
  ENV_NAME="$(sed -n 's/^[[:space:]]*environment:[[:space:]]*\([A-Za-z0-9_.-]*\).*/\1/p' "${WORKFLOW_PATH}" | head -n 1)"
fi

echo "=== npm Bootstrap ==="
echo "Registry:    ${REGISTRY}"
echo "Repo:        ${REPO}"
echo "Workflow:    ${WORKFLOW}"
echo "Environment: ${ENV_NAME:-<none>}"

if ! npm whoami --registry="${REGISTRY}" >/dev/null 2>&1; then
  echo "Not logged in to ${REGISTRY}; launching interactive npm login..."
  npm login --registry="${REGISTRY}"
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

for pkg_dir in "${NPM_DIR}"/*/; do
  dir_name="$(basename "${pkg_dir}")"
  [ "${dir_name}" = "scripts" ] && continue
  [ -f "${pkg_dir}package.json.tpl" ] || continue

  pkg_name="$(sed -n 's/^[[:space:]]*"name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "${pkg_dir}package.json.tpl" | head -n 1)"
  if [ -z "${pkg_name}" ]; then
    echo "Skipping ${dir_name}: could not parse package name"
    continue
  fi

  if npm view "${pkg_name}" version --registry="${REGISTRY}" >/dev/null 2>&1; then
    echo "[ok] ${pkg_name} already exists on npm"
  else
    echo "[publish] ${pkg_name}@${PLACEHOLDER_VERSION} (placeholder)..."
    stage="${TMP_DIR}/${dir_name}"
    mkdir -p "${stage}"
    sed "s/{{VERSION}}/${PLACEHOLDER_VERSION}/g" "${pkg_dir}package.json.tpl" >"${stage}/package.json"
    [ -f "${pkg_dir}LICENSE" ] && cp "${pkg_dir}LICENSE" "${stage}/"
    [ -f "${pkg_dir}README.md" ] && cp "${pkg_dir}README.md" "${stage}/"
    npm publish "${stage}" --access public --registry="${REGISTRY}"
  fi

  existing_trust="$(npm trust list "${pkg_name}" --json --registry="${REGISTRY}" 2>/dev/null || true)"
  if printf '%s' "${existing_trust}" | grep -q "\"${WORKFLOW}\""; then
    echo "[ok] trust already configured for ${pkg_name} (${WORKFLOW})"
    continue
  fi

  echo "[trust] ${pkg_name} -> ${REPO} (${WORKFLOW}, env=${ENV_NAME:-none})..."
  if [ -n "${ENV_NAME}" ]; then
    npm trust github "${pkg_name}" \
      --file="${WORKFLOW}" \
      --repo="${REPO}" \
      --env="${ENV_NAME}" \
      --registry="${REGISTRY}" \
      --allow-publish \
      --yes
  else
    npm trust github "${pkg_name}" \
      --file="${WORKFLOW}" \
      --repo="${REPO}" \
      --registry="${REGISTRY}" \
      --allow-publish \
      --yes
  fi
done

echo "✅ npm bootstrap complete!"
