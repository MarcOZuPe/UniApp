#!/bin/sh
set -eu

# Volúmenes creados por versiones anteriores pueden pertenecer a root.
mkdir -p /app/data
chown -R uniapp:uniapp /app/data

exec su-exec uniapp "$@"
