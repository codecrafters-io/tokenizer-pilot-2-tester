#!/bin/sh
# tiktoken with one mistake: endofprompt_wrong_id. See ../mistakes.py.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/../mistakes.py" endofprompt_wrong_id "$@"
