#!/bin/sh
# Start a program with the settings in the whatsapp-mcp env file, then exec it. Used by the launchd
# units in deploy/launchd/. The env file lives outside the repository, holds the tokens and is never
# committed; it must be readable by its owner only (chmod 600).
#
# Usage: run-with-env.sh <program> [arguments...]
set -eu

ENV_FILE="${WHATSAPP_MCP_ENV_FILE:-$HOME/Library/Application Support/whatsapp-mcp/env}"

if [ ! -f "$ENV_FILE" ]; then
	echo "run-with-env: $ENV_FILE not found (copy deploy/env.example there)" >&2
	exit 78
fi
mode=$(stat -f %Lp "$ENV_FILE")
if [ "$mode" != "600" ]; then
	echo "run-with-env: $ENV_FILE must be mode 600, not $mode (run: chmod 600 \"$ENV_FILE\")" >&2
	exit 78
fi
if [ "$#" -eq 0 ]; then
	echo "run-with-env: no program given" >&2
	exit 64
fi

set -a
# shellcheck source=/dev/null
. "$ENV_FILE"
set +a
exec "$@"
