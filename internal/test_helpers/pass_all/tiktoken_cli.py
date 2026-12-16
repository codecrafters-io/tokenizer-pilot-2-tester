"""The real product behind this challenge's command line.

tiktoken is a library, not a program, so this wraps it in the challenge's commands. Every answer comes from
tiktoken itself: its BPE, its patterns and its special tokens. The only things defined here are the command
line and the default vocabulary, where each of the 256 bytes is its own token.
"""

import os
import sys

# tiktoken caches every ranks file it reads, local ones too, by path. The tester writes new files, so read them
# each time.
os.environ["TIKTOKEN_CACHE_DIR"] = ""

import tiktoken
from tiktoken.load import load_tiktoken_bpe
from tiktoken_ext import openai_public


def build_encoding(name, ranks_path, pattern=None):
    if ranks_path is None:
        mergeable_ranks = {bytes([i]): i for i in range(256)}
    else:
        mergeable_ranks = load_tiktoken_bpe(ranks_path)

    if name == "cl100k_base":
        # cl100k_base's pattern and special tokens, without downloading its ranks file.
        definition = openai_public.cl100k_base.__code__
        pat_str = next(c for c in definition.co_consts if isinstance(c, str) and c.startswith("'(?i:"))
        special_tokens = {
            openai_public.ENDOFTEXT: 100257,
            openai_public.FIM_PREFIX: 100258,
            openai_public.FIM_MIDDLE: 100259,
            openai_public.FIM_SUFFIX: 100260,
            openai_public.ENDOFPROMPT: 100276,
        }
    elif name is None:
        pat_str = openai_public.r50k_pat_str
        special_tokens = {}
    else:
        raise SystemExit(f"unknown encoding: {name}")

    return tiktoken.Encoding(
        name or "default", pat_str=pattern or pat_str, mergeable_ranks=mergeable_ranks, special_tokens=special_tokens
    )


def parse(argv):
    """Splits a command line into its command, its flags and the rest."""
    command, args = argv[0], argv[1:]
    options = {"--encoding": None, "--ranks": None, "--allowed-special": None}
    while args and args[0] in options:
        options[args[0]] = args[1]
        args = args[2:]
    return command, options, args


def main(argv):
    command, options, args = parse(argv)
    encoding = build_encoding(options["--encoding"], options["--ranks"])

    if command == "encode":
        allowed = "all" if options["--allowed-special"] == "all" else set()
        try:
            tokens = encoding.encode(args[0], allowed_special=allowed)
        except ValueError as e:
            print(str(e), file=sys.stderr)
            return 1
        print(" ".join(map(str, tokens)))
    elif command == "decode":
        text = encoding.decode([int(arg) for arg in args], errors="replace")
        sys.stdout.buffer.write(text.encode("utf-8") + b"\n")
    else:
        print(f"unknown command: {command}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
