#!/bin/sh
# tiktoken with one mistake: row_position_ids. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" row_position_ids "$@"
