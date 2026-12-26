#!/usr/bin/env bash
# Start Arena node + plugin (via canopy), API, and check health.
set -e
export PATH="$HOME/tools/go/bin:$PATH"
NODE_DIR="${ARENA_NODE_DIR:-/tmp/arena-node}"
mkdir -p "$NODE_DIR/plugin/go" /tmp/plugin
(cd chain/plugin && go build -o "$NODE_DIR/plugin/go/go-plugin" .)
cp chain/plugin/pluginctl.sh "$NODE_DIR/plugin/go/"
chmod +x "$NODE_DIR/plugin/go/"*
setsid /tmp/canopy start --data-dir "$NODE_DIR" --password arena-test > /tmp/node.log 2>&1 < /dev/null &
sleep 12
curl -s -X POST 127.0.0.1:51002/v1/query/height -d '{}'; echo
(cd api && ARENA_WEB_DIR="$PWD/../web" go run . > /tmp/arena-api.log 2>&1 &)
sleep 3
curl -s 127.0.0.1:8080/api/status; echo
echo "Arena up: http://localhost:8080"
