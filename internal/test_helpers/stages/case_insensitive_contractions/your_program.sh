#!/bin/sh
# tiktoken with one mistake: case_insensitive_contractions. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" case_insensitive_contractions "$@"
