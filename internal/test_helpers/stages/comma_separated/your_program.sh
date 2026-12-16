#!/bin/sh
# tiktoken with one mistake: comma_separated. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" comma_separated "$@"
