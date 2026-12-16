#!/bin/sh
# tiktoken with one mistake: ascii_digits_gpt2. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" ascii_digits_gpt2 "$@"
