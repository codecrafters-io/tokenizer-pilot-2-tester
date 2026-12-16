#!/bin/sh
# tiktoken with one mistake: no_split. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" no_split "$@"
