#!/bin/sh
# tiktoken with one mistake: strip_decoded. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" strip_decoded "$@"
