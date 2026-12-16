#!/bin/sh
# tiktoken with one mistake: no_space_before_punctuation. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" no_space_before_punctuation "$@"
