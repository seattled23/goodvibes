#!/usr/bin/env bash
set -euo pipefail

# Safe helper: writes the GITHUB_TOKEN env var to a .env file in the repo root
# This script does NOT print the token or commit the file. Run locally only.

if [ -z "${GITHUB_TOKEN-}" ]; then
  echo "Error: GITHUB_TOKEN is not set in the environment." >&2
  echo "Set it and re-run: export GITHUB_TOKEN=..." >&2
  exit 1
fi

ENV_FILE=".env"
TMP_FILE=".env.tmp"

# Ensure we do not accidentally include the example file contents
cat > "$TMP_FILE" <<EOF
# Local environment for Drift Guard (DO NOT COMMIT)
GITHUB_TOKEN="$GITHUB_TOKEN"
EOF

# Move into place and restrict permissions
mv "$TMP_FILE" "$ENV_FILE"
chmod 600 "$ENV_FILE"

echo "Wrote token to $ENV_FILE (file permission 600)."