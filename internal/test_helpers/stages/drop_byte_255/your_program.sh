#!/bin/sh
# tiktoken with one mistake: drop_byte_255. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" drop_byte_255 "$@"
