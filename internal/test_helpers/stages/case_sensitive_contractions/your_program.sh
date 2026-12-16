#!/bin/sh
# tiktoken with one mistake: case_sensitive_contractions. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" case_sensitive_contractions "$@"
