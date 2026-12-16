#!/bin/sh
# tiktoken with one mistake: drop_text_after_last_special. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" drop_text_after_last_special "$@"
