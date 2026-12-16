.PHONY: release build test test_with_tiktoken test_in_docker record_fixtures record_tiktoken_answers copy_course_file update_tester_utils

current_version_number := $(shell git tag --list "v*" | sort -V | tail -n 1 | cut -c 2-)
next_version_number := $(shell echo $$(($(current_version_number)+1)))

release:
	git tag v$(next_version_number)
	git push origin main v$(next_version_number)

build:
	go build -o dist/main.out ./cmd/tester

test:
	go test -count=1 -v ./internal/...

record_fixtures:
	CODECRAFTERS_RECORD_FIXTURES=true make test

# Runs every stage against pass_all, which is tiktoken behind the challenge's command line.
test_with_tiktoken: build
	CODECRAFTERS_REPOSITORY_DIR=$(shell pwd)/internal/test_helpers/pass_all \
	CODECRAFTERS_TEST_CASES_JSON='[{"slug":"ym1","tester_log_prefix":"stage-1","title":"Stage #1: Encode text as bytes"},{"slug":"xq7","tester_log_prefix":"stage-2","title":"Stage #2: Encode and decode UTF-8"},{"slug":"iq1","tester_log_prefix":"stage-3","title":"Stage #3: Read a ranks file"},{"slug":"jg9","tester_log_prefix":"stage-4","title":"Stage #4: Merge byte pairs"},{"slug":"bu7","tester_log_prefix":"stage-5","title":"Stage #5: Split text into pieces"},{"slug":"km9","tester_log_prefix":"stage-6","title":"Stage #6: Encode with cl100k_base"},{"slug":"fu9","tester_log_prefix":"stage-7","title":"Stage #7: Handle special tokens"}]' \
	$(shell pwd)/dist/main.out

# The tests need tiktoken, so this runs them in docker_test/Dockerfile's image.
test_in_docker:
	docker build -t tokenizer-tester-test -f docker_test/Dockerfile .
	docker run --rm -v $(shell pwd):/home/runner/work/tokenizer-pilot-2-tester/tokenizer-pilot-2-tester tokenizer-tester-test make test

# Records tiktoken's answers that the Go port is checked against. Needs tiktoken and regex.
record_tiktoken_answers:
	python3 scripts/record_tiktoken_answers.py internal/assets/cl100k_base.tiktoken.gz

copy_course_file:
	cp ../build-your-own-tokenizer-pilot-2/course-definition.yml internal/test_helpers/course_definition.yml

update_tester_utils:
	go get -u github.com/codecrafters-io/tester-utils
