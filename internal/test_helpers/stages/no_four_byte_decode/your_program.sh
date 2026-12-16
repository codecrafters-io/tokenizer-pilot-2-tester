#!/bin/sh
# tiktoken with one mistake: no_four_byte_decode. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" no_four_byte_decode "$@"
