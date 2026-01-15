#!/usr/bin/env bash
set -euo pipefail

# PoC compliance scanner: checks for forbidden 'schemas' directories and eBPF kernel-write calls
# (This is a lightweight scan for CI and local checks; production checks should be more advanced.)

ROOT=${1:-.}

# 1) Forbidden directory
if rg -n --hidden --glob '!vendor' "^$" "$ROOT/schemas" >/dev/null 2>&1; then
  echo "Found top-level 'schemas' directory - remove it to pass compliance checks." >&2
  exit 2
fi

# 2) eBPF suspicious symbols (simple grep)
if rg -n "bpf_map_update_elem|bpf_map_lookup_elem|bpf_update_elem|bpf_set_hash" "$ROOT" >/dev/null 2>&1; then
  echo "Found suspicious eBPF write calls. Ensure eBPF programs are read-only." >&2
  rg -n "bpf_map_update_elem|bpf_map_lookup_elem|bpf_update_elem|bpf_set_hash" "$ROOT" || true
  exit 2
fi

echo "Compliance checks passed. (PoC scan)"