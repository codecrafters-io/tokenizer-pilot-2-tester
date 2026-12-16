#!/bin/sh
# tiktoken with one mistake: refuse_only_whole_words. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" refuse_only_whole_words "$@"
