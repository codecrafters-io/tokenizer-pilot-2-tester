#!/bin/sh
# tiktoken with one mistake: one_replacement_per_run. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" one_replacement_per_run "$@"
