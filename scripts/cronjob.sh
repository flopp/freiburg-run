#!/usr/bin/env bash

# Run the website generator and deploy the output to the target directory

set -euo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" &> /dev/null && pwd)
TARGET=/var/www/virtual/floppnet/freiburg.run/

rm -rf "${SCRIPT_DIR}/out"

(cd "${SCRIPT_DIR}/repo" && ../generate-linux \
    -config "${SCRIPT_DIR}/config.json" \
    -out "${SCRIPT_DIR}/out")

cp -a "${SCRIPT_DIR}/out/." "${TARGET}"
chmod -R a+rx "${TARGET}"

# find "${TARGET}" -type f | xargs ls -la

# uberspace web header set freiburg.run/embed Content-Security-Policy "frame-ancestors 'self' https:;"