#!/bin/sh
set -eu
for layer in domain app infra; do
  case "$layer" in
    domain) denied='libs|apps|platform' ;;
    app) denied='libs/infra|apps|platform' ;;
    infra) denied='apps|platform' ;;
  esac
  if go list -f '{{range .Imports}}{{println .}}{{end}}' ./libs/"$layer" | grep -E "^github.com/mxshdev/minipick/($denied)(/|$)"; then exit 1; fi
done
