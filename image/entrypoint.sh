#!/usr/bin/env bash
/usr/local/bin/forward-8080.sh &
if [ $# -gt 0 ]; then
  exec "$@"
else
  exec bash
fi
