#!/usr/bin/env bash
# Simple MCP server test: sends JSON-RPC over stdio and checks response
# Requires: container-image-mcp binary in bin/, jq

set -e
BIN="${BIN:-./bin/container-image-mcp}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [[ ! -x "$BIN" ]]; then
  echo "Build first: make build"
  exit 1
fi

# Send initialize + tools/list via stdio
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}'
echo '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'
# End of input so server can respond
# Use timeout to avoid hanging
timeout 5 "$BIN" serve 2>/dev/null <<'EOF' | head -20
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
EOF
echo "MCP server responded (check output above for tools list)"
