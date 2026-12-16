#!/bin/sh
# tiktoken with one mistake: merge_left_to_right. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" merge_left_to_right "$@"
