#!/usr/bin/env bash
# DuckArrow Data Studio — 1-Line WSL 2 & Linux Installer
# Usage: curl -fsSL https://stephaneheckel.github.io/duckarrow-hub/install.sh | bash
set -euo pipefail

REPO="stephaneheckel/duckarrow-hub"
IMAGE="ghcr.io/stephaneheckel/duckarrow-data-studio:latest"
BASE_URL="https://github.com/${REPO}/releases/latest/download"
PORT="${DUCKARROW_PORT:-8080}"

echo ""
echo "  DuckArrow Data Studio — WSL 2 / Linux Installer"
echo "  ==============================================="

# Mode A: If Docker is installed & running, deploy the multi-arch container (fastest, includes Python + uv + DuckDB + Iceberg)
if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
  echo "[1/2] Docker detected — pulling ${IMAGE}..."
  docker pull "${IMAGE}"
  if docker ps -a --format '{{.Names}}' | grep -qx 'duckarrow'; then
    echo "      Updating existing 'duckarrow' container (workspace volume preserved)..."
    docker rm -f duckarrow >/dev/null
  fi
  echo "[2/2] Starting DuckArrow Data Studio on http://localhost:${PORT}..."
  docker run -d \
    --name duckarrow \
    --restart unless-stopped \
    -p "${PORT}:8080" \
    -v duckarrow_workspace:/workspace \
    "${IMAGE}" >/dev/null
  echo ""
  echo "  DuckArrow Data Studio is running!"
  echo "  Open in your browser: http://localhost:${PORT}"
  echo "  Logs: docker logs -f duckarrow"
  echo ""
  exit 0
fi

# Mode B: Native Linux / WSL 2 install (zero Docker required)
ARCH="$(uname -m)"
if [ "$ARCH" != "x86_64" ] && [ "$ARCH" != "amd64" ]; then
  echo "ERROR: Native Linux binary currently targets x86_64/amd64 (detected: ${ARCH}). Install Docker to run the linux/arm64 image."
  exit 1
fi

INSTALL_DIR="${HOME}/.local/share/duckarrow"
BIN_DIR="${HOME}/.local/bin"
WORKSPACE_DIR="${HOME}/duckarrow/workspace"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "[1/4] Downloading latest release from ${REPO}..."
curl -fsSL "${BASE_URL}/duckarrow-linux-amd64.tar.gz" -o "${TMP_DIR}/duckarrow-linux-amd64.tar.gz"
curl -fsSL "${BASE_URL}/SHA256SUMS.txt" -o "${TMP_DIR}/SHA256SUMS.txt"

echo "[2/4] Verifying SHA-256 checksum..."
EXPECTED="$(grep 'duckarrow-linux-amd64.tar.gz$' "${TMP_DIR}/SHA256SUMS.txt" | awk '{print $1}' | head -n 1 || true)"
if [ -n "$EXPECTED" ]; then
  ACTUAL="$(sha256sum "${TMP_DIR}/duckarrow-linux-amd64.tar.gz" | awk '{print $1}')"
  if [ "$ACTUAL" != "$EXPECTED" ]; then
    echo "ERROR: SHA-256 mismatch (expected ${EXPECTED}, got ${ACTUAL})"
    exit 1
  fi
  echo "      SHA-256 verified (${ACTUAL:0:12}...)"
fi

echo "[3/4] Installing binaries & plugins to ${INSTALL_DIR}..."
mkdir -p "${INSTALL_DIR}" "${BIN_DIR}" "${WORKSPACE_DIR}"
tar -xzf "${TMP_DIR}/duckarrow-linux-amd64.tar.gz" -C "${INSTALL_DIR}"
chmod +x "${INSTALL_DIR}/duckarrow" "${INSTALL_DIR}/duckarrow-web" "${INSTALL_DIR}"/plugins/plugin-* 2>/dev/null || true
ln -sf "${INSTALL_DIR}/duckarrow" "${BIN_DIR}/duckarrow"
ln -sf "${INSTALL_DIR}/duckarrow-web" "${BIN_DIR}/duckarrow-web"

MIN_DUCKDB="2.0.1"
version_ge() {
  [ "$(printf '%s\n%s\n' "$2" "$1" | sort -V | head -n1)" = "$2" ]
}

NEED_DUCKDB=1
if command -v duckdb >/dev/null 2>&1; then
  CUR_VER="$(duckdb --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -n1 || true)"
  if [ -n "$CUR_VER" ] && version_ge "$CUR_VER" "$MIN_DUCKDB"; then
    NEED_DUCKDB=0
    echo "[4/4] DuckDB CLI OK (v${CUR_VER} >= v${MIN_DUCKDB})."
  else
    echo "[4/4] DuckDB CLI v${CUR_VER:-unknown} is older than required v${MIN_DUCKDB} — upgrading..."
  fi
else
  echo "[4/4] DuckDB CLI not found — installing (>= v${MIN_DUCKDB})..."
fi

if [ "$NEED_DUCKDB" -eq 1 ]; then
  curl -fsSL https://install.duckdb.org | sh
  if [ -x "${HOME}/.duckdb/cli/latest/duckdb" ]; then
    ln -sf "${HOME}/.duckdb/cli/latest/duckdb" "${BIN_DIR}/duckdb"
  fi
  export PATH="${BIN_DIR}:${HOME}/.duckdb/cli/latest:${PATH}"
  "${BIN_DIR}/duckdb" --version || duckdb --version
  ("${BIN_DIR}/duckdb" -c "INSTALL quack; INSTALL httpfs; INSTALL sqlite; INSTALL iceberg;" >/dev/null 2>&1 || true)
fi

if ! command -v uv >/dev/null 2>&1 && [ ! -x "${BIN_DIR}/uv" ]; then
  echo "[5/5] Installing uv (Python package runner for PYTHON_SCRIPT nodes)..."
  curl -LsSf https://astral.sh/uv/install.sh | sh >/dev/null 2>&1 || true
else
  echo "[5/5] uv already installed."
fi

echo ""
echo "  Installed successfully!"
echo "  Start DuckArrow Studio Web:"
echo "    PATH=\"${BIN_DIR}:\$PATH\" ${BIN_DIR}/duckarrow-web --web :${PORT} --workspace ${WORKSPACE_DIR} --plugins-dir ${INSTALL_DIR}/plugins"
echo ""
echo "  Then open: http://localhost:${PORT}"
echo ""
