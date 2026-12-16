#!/bin/sh
# The program every stage passes with: the real product, tiktoken, behind the challenge's command line. The tester
# runs this when CODECRAFTERS_REPOSITORY_DIR points at this folder. tiktoken must be installed for the Python that
# runs it, as it is in docker_test/Dockerfile. Set TIKTOKEN_PYTHON to use another Python.
exec "${TIKTOKEN_PYTHON:-python3}" "$(dirname "$0")/tiktoken_cli.py" "$@"
