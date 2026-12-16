#!/bin/sh
# tiktoken with one mistake: drop_control_bytes. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" drop_control_bytes "$@"
