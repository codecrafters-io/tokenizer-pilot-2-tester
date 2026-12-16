# tokenizer-pilot-2-tester

This is a program that validates your progress on the "Build your own Tokenizer" challenge.

## Running the tests

The tester checks stages against answers worked out by `internal/bpe.go` and `internal/pretokenize.go`, a Go port
of tiktoken's encoder and its `r50k_base` and `cl100k_base` patterns. `internal/bpe_test.go` checks the port
against tiktoken's own answers in `internal/testdata/tiktoken_answers.json` (`make record_tiktoken_answers`
records them again).

`internal/test_helpers/pass_all` is the real product, tiktoken, behind the challenge's command line, and the
fixtures in `internal/test_helpers/fixtures` are recorded against it. It needs Python with `tiktoken` installed,
as in `docker_test/Dockerfile`:

```sh
make test_in_docker
```

`internal/assets/cl100k_base.tiktoken.gz` is GPT-4's ranks file from
`https://openaipublic.blob.core.windows.net/encodings/cl100k_base.tiktoken`, embedded in the tester so stages 6
and 7 don't need the network.
