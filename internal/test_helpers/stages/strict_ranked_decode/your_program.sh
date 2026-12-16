#!/bin/sh
# tiktoken with one mistake: strict_ranked_decode. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" strict_ranked_decode "$@"
