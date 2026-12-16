#!/bin/sh
# tiktoken with one mistake: repeated_special_once. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" repeated_special_once "$@"
