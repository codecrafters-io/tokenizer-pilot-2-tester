#!/bin/sh
# tiktoken with one mistake: ascii_digits_cl100k. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" ascii_digits_cl100k "$@"
