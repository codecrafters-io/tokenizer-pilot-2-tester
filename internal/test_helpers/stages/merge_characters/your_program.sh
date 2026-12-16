#!/bin/sh
# tiktoken with one mistake: merge_characters. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" merge_characters "$@"
