#!/bin/sh
# tiktoken with one mistake: gpt2_pattern. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" gpt2_pattern "$@"
