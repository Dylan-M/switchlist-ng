#!/usr/bin/env bash
set -euo pipefail

# CI package smoke script
# - finds produced linux artifact in dist/
# - installs if .deb available, else extracts tarball
# - starts binary with --api --webui, waits for /api/health and /metrics

ROOT_DIR=$(pwd)
DIST_DIR="$ROOT_DIR/dist"

echo "Looking for linux artifact in $DIST_DIR"

# Prefer .tar.gz, then .deb, then .rpm, then fallback to first match
ARTIFACT=""
if [ -f "$(find "$DIST_DIR" -maxdepth 1 -type f -name "*.tar.gz" -print -quit 2>/dev/null)" ]; then
  ARTIFACT=$(find "$DIST_DIR" -maxdepth 1 -type f -name "*.tar.gz" -print -quit)
elif [ -f "$(find "$DIST_DIR" -maxdepth 1 -type f -name "*.tgz" -print -quit 2>/dev/null)" ]; then
  ARTIFACT=$(find "$DIST_DIR" -maxdepth 1 -type f -name "*.tgz" -print -quit)
elif [ -f "$(find "$DIST_DIR" -maxdepth 1 -type f -name "*.deb" -print -quit 2>/dev/null)" ]; then
  ARTIFACT=$(find "$DIST_DIR" -maxdepth 1 -type f -name "*.deb" -print -quit)
elif [ -f "$(find "$DIST_DIR" -maxdepth 1 -type f -name "*.rpm" -print -quit 2>/dev/null)" ]; then
  ARTIFACT=$(find "$DIST_DIR" -maxdepth 1 -type f -name "*.rpm" -print -quit)
else
  ARTIFACT=$(find "$DIST_DIR" -type f \( -name "*linux*" -o -name "*switchlist-ng*" \) -print -quit || true)
fi

if [ -z "$ARTIFACT" ]; then
  echo "No linux package artifact found in $DIST_DIR" >&2
  ls -la "$DIST_DIR" || true
  exit 1
fi

echo "Found artifact: $ARTIFACT"
TMPDIR=$(mktemp -d)
echo "Using tmpdir: $TMPDIR"

cleanup() {
  if [ -n "${PID:-}" ]; then
    echo "Stopping process $PID"
    kill "$PID" || true
    wait "$PID" 2>/dev/null || true
  fi
  # restore any backed-up config.yml
  if [ -f "$TMPDIR/config.yml.bak" ]; then
    echo "Restoring original config.yml"
    mv "$TMPDIR/config.yml.bak" "$ROOT_DIR/config.yml" || true
  elif [ -f "$TMPDIR/created_config" ]; then
    echo "Removing temporary config.yml"
    rm -f "$ROOT_DIR/config.yml" || true
  fi
  rm -rf "$TMPDIR"
}
trap cleanup EXIT

case "$ARTIFACT" in
  *.deb)
    echo "Installing .deb package"
    sudo apt-get update -y
    sudo apt-get install -y --no-install-recommends dpkg-dev || true
    sudo dpkg -i "$ARTIFACT" || sudo apt-get install -f -y || true
    # try to find installed binary path
    BIN_PATH=$(command -v switchlist-ng || true)
    if [ -z "$BIN_PATH" ]; then
      # fallback: extract control data to find binary
      dpkg-deb -x "$ARTIFACT" "$TMPDIR"
      BIN_PATH=$(find "$TMPDIR" -type f -name 'switchlist-ng*' -print -quit || true)
    fi
    ;;
  *.tar.gz|*.tgz)
    echo "Extracting tarball"
    tar -xzf "$ARTIFACT" -C "$TMPDIR"
    BIN_PATH=$(find "$TMPDIR" -type f -name 'switchlist-ng*' -print -quit || true)
    ;;
  *.zip)
    echo "Extracting zip"
    unzip -q "$ARTIFACT" -d "$TMPDIR"
    BIN_PATH=$(find "$TMPDIR" -type f -name 'switchlist-ng*' -print -quit || true)
    ;;
  *.rpm)
    echo "RPM artifact found; extracting binary via rpm2cpio"
    if ! command -v rpm2cpio >/dev/null 2>&1; then
      sudo apt-get update -y
      sudo apt-get install -y rpm2cpio cpio || true
    fi
    # Extract inside the tempdir and forbid absolute paths so files
    # aren't written to /usr on the runner.
    rpm2cpio "$ARTIFACT" | (cd "$TMPDIR" && cpio --no-absolute-filenames -idmv)
    BIN_PATH=$(find "$TMPDIR" -type f -name 'switchlist-ng*' -print -quit || true)
    ;;
  *)
    echo "Unknown artifact type; attempting to treat as binary"
    if [ -x "$ARTIFACT" ]; then
      BIN_PATH="$ARTIFACT"
    else
      # Try to detect ELF/mach-o executables even when the exec bit isn't set
      if command -v file >/dev/null 2>&1; then
        FILE_TYPE=$(file -b "$ARTIFACT" || true)
        case "$FILE_TYPE" in
          *ELF*|*executable*|*Mach-O*)
            echo "Detected executable filetype: $FILE_TYPE"
            BIN_PATH="$ARTIFACT"
            ;;
          *)
            echo "Cannot handle artifact (unknown file type): $ARTIFACT ($FILE_TYPE)" >&2
            exit 2
            ;;
        esac
      else
        # Fallback: check ELF magic bytes
        if head -c4 "$ARTIFACT" | grep -q $'\x7fELF'; then
          echo "Detected ELF binary via magic bytes"
          BIN_PATH="$ARTIFACT"
        else
          echo "Cannot handle artifact: $ARTIFACT" >&2
          exit 2
        fi
      fi
    fi
    ;;
esac

if [ -z "${BIN_PATH:-}" ]; then
  echo "No binary named 'switchlist-ng' found after extraction" >&2
  ls -la "$TMPDIR" || true
  exit 3
fi

echo "Located binary: $BIN_PATH"
chmod +x "$BIN_PATH" || true

# Ensure metrics are enabled for the smoke run by creating a temporary config.yml
# Backup any existing config.yml in the repo root and restore it on exit.
if [ -f "$ROOT_DIR/config.yml" ]; then
  echo "Backing up existing config.yml"
  mv "$ROOT_DIR/config.yml" "$TMPDIR/config.yml.bak"
else
  # mark that we created the config so cleanup will remove it
  touch "$TMPDIR/created_config"
fi

cat > "$ROOT_DIR/config.yml" <<'YAML'
server:
  metrics: true
YAML

LOGFILE=$(mktemp /tmp/switchlist-smoke.XXXXXX)
echo "Starting binary (logging to $LOGFILE)"
env LANG=en_US.UTF-8 LC_ALL=en_US.UTF-8 "$BIN_PATH" --api --webui &> "$LOGFILE" &
PID=$!
echo "Started pid $PID"

echo "Waiting for server to start (http://localhost:7713/health)..."
for i in $(seq 1 30); do
  if curl -fsS --max-time 2 http://localhost:7713/health >/dev/null 2>&1; then
    echo "Health endpoint OK"
    break
  fi
  sleep 1
done

if ! curl -fsS --max-time 2 http://localhost:7713/health >/dev/null 2>&1; then
  echo "Health endpoint failed; last logs:" >&2
  tail -n 200 "$LOGFILE" >&2 || true
  exit 4
fi

if ! curl -fsS --max-time 2 http://localhost:7713/metrics >/dev/null 2>&1; then
  echo "Metrics endpoint missing or failed; last logs:" >&2
  tail -n 200 "$LOGFILE" >&2 || true
  exit 5
fi

echo "Smoke test passed"
echo "Stopping binary"
kill "$PID" || true
wait "$PID" 2>/dev/null || true
rm -f "$LOGFILE"

exit 0
