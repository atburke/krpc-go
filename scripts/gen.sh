#!/bin/bash
set -e

# Extract the absolute path of the pinned Go 1.24 tool binary
PLUGIN_PATH=$(go tool -n protoc-gen-go)

# Run protoc using that exact binary path
protoc --plugin=protoc-gen-go="$PLUGIN_PATH" --go_out=. --go_opt=paths=source_relative krpc.proto
