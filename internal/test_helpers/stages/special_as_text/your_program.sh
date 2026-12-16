#!/bin/sh
# tiktoken with one mistake: special_as_text. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" special_as_text "$@"
