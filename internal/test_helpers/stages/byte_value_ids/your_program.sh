#!/bin/sh
# tiktoken with one mistake: byte_value_ids. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" byte_value_ids "$@"
