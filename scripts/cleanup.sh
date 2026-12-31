#!/usr/bin/env bash

# Remove stale files older than 1 day in the target directory

set -euo pipefail

TARGET=/var/www/virtual/floppnet/freiburg.run/

# Determine all files in the target directory that are older than 1 day
FILES=($(find "$TARGET" -type f -mtime +1))

# Print $FILES with the age.
for FILE in "${FILES[@]}"; do
    AGE=$(( ( $(date +%s) - $(stat -c %Y "$FILE") ) / 86400 ))
    echo "$(printf "%2dd %s" "$AGE" "$FILE")"
done
echo "Total files to delete: ${#FILES[@]}"
echo

# ask for confirmation before deleting the files
# read from the terminal directly so the prompt also shows when stdin is not a TTY
if ! read -p "Delete? (y/N) " confirm < /dev/tty; then
    echo "Error: no terminal available for confirmation (use 'ssh -t' or an interactive session)." >&2
    exit 1
fi
if [[ "$confirm" != "y" && "$confirm" != "Y" ]]; then
    echo "Aborted."
    exit 0
fi

# Delete $FILES
for FILE in "${FILES[@]}"; do
    rm -f "$FILE"
done
