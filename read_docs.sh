#!/bin/bash

for file in docs/*; do
  if [ -f "$file" ]; then
    echo "===== $file ====="
    cat "$file"
    echo
  fi
done