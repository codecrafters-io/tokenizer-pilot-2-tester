"""Programs with one mistake each, which the tester's own tests run to record how it reports them.

Each is the real product (tiktoken, through pass_all's command line) with one thing done the way a learner
might get it wrong. The first argument names the mistake.
"""

import os
import re
import sys

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "pass_all"))

import tiktoken  # noqa: E402
import tiktoken_cli  # noqa: E402
from tiktoken.load import load_tiktoken_bpe  # noqa: E402
from tiktoken_ext import openai_public  # noqa: E402


def merge_left_to_right(piece, ranks):
    parts = [bytes([b]) for b in piece]
    merged = True
    while merged:
        merged = False
        for i in range(len(parts) - 1):
            if parts[i] + parts[i + 1] in ranks:
                parts[i : i + 2] = [parts[i] + parts[i + 1]]
                merged = True
                break
    return [ranks[part] for part in parts]


def main(mistake, argv):
    command, options, args = tiktoken_cli.parse(argv)

    if mistake == "comma_separated" and command == "encode":
        print(", ".join(str(b) for b in args[0].encode()))
    elif mistake == "strict_utf8_decode" and command == "decode":
        try:
            print(bytes(int(arg) for arg in args).decode("utf-8"))
        except UnicodeDecodeError as e:
            print(f"UnicodeDecodeError: {e}", file=sys.stderr)
            return 1
    elif mistake == "byte_value_ids" and command == "decode":
        ranks = {rank: token for token, rank in load_tiktoken_bpe(options["--ranks"]).items()}
        data = b"".join(bytes([int(arg)]) if int(arg) < 256 else ranks[int(arg)] for arg in args)
        print(data.decode("utf-8", errors="replace"))
    elif mistake == "merge_left_to_right" and command == "encode" and options["--ranks"]:
        print(" ".join(map(str, merge_left_to_right(args[0].encode(), load_tiktoken_bpe(options["--ranks"])))))
    elif mistake == "no_split" and command == "encode" and options["--ranks"]:
        encoding = tiktoken_cli.build_encoding(options["--encoding"], options["--ranks"], pattern=r"[\s\S]+")
        print(" ".join(map(str, encoding.encode(args[0]))))
    elif mistake == "gpt2_pattern" and command == "encode":
        encoding = tiktoken_cli.build_encoding(None, options["--ranks"])
        print(" ".join(map(str, encoding.encode(args[0]))))
    elif mistake == "special_as_text" and command == "encode":
        encoding = tiktoken_cli.build_encoding(options["--encoding"], options["--ranks"])
        print(" ".join(map(str, encoding.encode(args[0], disallowed_special=()))))
    elif mistake == "one_replacement_per_run" and command == "decode":
        # Like Go's strings.ToValidUTF8: a whole run of invalid bytes becomes one U+FFFD.
        text = bytes(int(arg) for arg in args).decode("utf-8", errors="replace")
        sys.stdout.buffer.write(re.sub("\ufffd+", "\ufffd", text).encode("utf-8") + b"\n")
    elif mistake == "endofprompt_wrong_id" and options["--encoding"] == "cl100k_base":
        # <|endofprompt|> numbered right after <|fim_suffix|>, as 100261 instead of 100276.
        right = tiktoken_cli.build_encoding(options["--encoding"], options["--ranks"])
        special_tokens = dict(right._special_tokens, **{openai_public.ENDOFPROMPT: 100261})
        encoding = tiktoken.Encoding("wrong", pat_str=right._pat_str, mergeable_ranks=right._mergeable_ranks,
                                     special_tokens=special_tokens)
        if command == "encode":
            allowed = "all" if options["--allowed-special"] == "all" else set()
            try:
                print(" ".join(map(str, encoding.encode(args[0], allowed_special=allowed))))
            except ValueError as e:
                print(str(e), file=sys.stderr)
                return 1
        else:
            try:
                text = encoding.decode([int(arg) for arg in args], errors="replace")
            except KeyError as e:
                print(f"unknown token id: {e}", file=sys.stderr)
                return 1
            sys.stdout.buffer.write(text.encode("utf-8") + b"\n")
    else:
        return tiktoken_cli.main(argv)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1], sys.argv[2:]))
