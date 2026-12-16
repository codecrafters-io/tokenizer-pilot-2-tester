"""Programs with one mistake each, which the tester's own tests run to record how it reports them.

Each is the real product (tiktoken, through pass_all's command line) with one thing done the way a learner
might get it wrong. The first argument names the mistake.
"""

import base64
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


def merge_characters(text, ranks):
    """Merges by lowest rank, but starts from whole characters instead of single bytes."""
    parts = [c.encode("utf-8") for c in text]
    while len(parts) > 1:
        best = None
        for i in range(len(parts) - 1):
            rank = ranks.get(parts[i] + parts[i + 1])
            if rank is not None and (best is None or rank < best[0]):
                best = (rank, i)
        if best is None:
            break
        i = best[1]
        parts[i : i + 2] = [parts[i] + parts[i + 1]]
    return [ranks[part] for part in parts]


def ascii_digits(pattern):
    pattern = pattern.replace(r"[^\s\p{L}\p{N}]", r"[^\s\p{L}0-9]").replace(r"[^\r\n\p{L}\p{N}]", r"[^\r\n\p{L}0-9]")
    return pattern.replace(r"\p{N}", "[0-9]")


def encode_with_pattern(options, args, change):
    """Encodes with the encoding's own pattern changed, the way a learner could copy it wrong."""
    right = tiktoken_cli.build_encoding(options["--encoding"], options["--ranks"])
    pattern = change(right._pat_str)
    assert pattern != right._pat_str
    encoding = tiktoken_cli.build_encoding(options["--encoding"], options["--ranks"], pattern=pattern)
    print(" ".join(map(str, encoding.encode(args[0]))))


def lossy_decode(args):
    return bytes(int(arg) for arg in args).decode("utf-8", errors="replace")


def write_line(text):
    sys.stdout.buffer.write(text.encode("utf-8") + b"\n")


def main(mistake, argv):
    command, options, args = tiktoken_cli.parse(argv)

    if mistake == "comma_separated" and command == "encode":
        print(", ".join(str(b) for b in args[0].encode()))
    elif mistake == "zero_padded" and command == "encode":
        print(" ".join(f"{b:04d}" for b in args[0].encode()))
    elif mistake == "drop_control_bytes" and command == "encode":
        print(" ".join(str(b) for b in args[0].encode() if b >= 32))
    elif mistake == "no_four_byte_decode" and command == "decode":
        # A decoder that only knows characters of up to three bytes.
        write_line("".join(c if ord(c) < 0x10000 else "\ufffd" for c in lossy_decode(args)))
    elif mistake == "drop_byte_255" and command == "decode":
        write_line(bytes(int(arg) for arg in args if int(arg) != 255).decode("utf-8", errors="replace"))
    elif mistake == "strip_decoded" and command == "decode":
        write_line(lossy_decode(args).strip())
    elif mistake == "row_position_ids" and command == "decode" and options["--ranks"]:
        # Each row's position in the file taken as its id, instead of the rank written on it.
        with open(options["--ranks"], "rb") as f:
            tokens = [base64.b64decode(line.split()[0]) for line in f.read().splitlines() if line]
        write_line(b"".join(tokens[int(arg)] for arg in args).decode("utf-8", errors="replace"))
    elif mistake == "strict_ranked_decode" and command == "decode" and options["--ranks"]:
        ranks = {rank: token for token, rank in load_tiktoken_bpe(options["--ranks"]).items()}
        try:
            write_line(b"".join(ranks[int(arg)] for arg in args).decode("utf-8"))
        except UnicodeDecodeError as e:
            print(f"UnicodeDecodeError: {e}", file=sys.stderr)
            return 1
    elif mistake == "merge_characters" and command == "encode" and options["--ranks"]:
        print(" ".join(map(str, merge_characters(args[0], load_tiktoken_bpe(options["--ranks"])))))
    elif mistake == "ascii_digits_gpt2" and command == "encode" and options["--ranks"]:
        encode_with_pattern(options, args, ascii_digits)
    elif mistake == "no_space_before_punctuation" and command == "encode" and options["--ranks"]:
        encode_with_pattern(options, args, lambda p: p.replace(r" ?[^\s\p{L}\p{N}]++", r"[^\s\p{L}\p{N}]++"))
    elif mistake == "case_insensitive_contractions" and command == "encode" and options["--ranks"]:
        encode_with_pattern(options, args, lambda p: p.replace("'(?:", "'(?i:"))
    elif mistake == "ascii_digits_cl100k" and command == "encode" and options["--encoding"] == "cl100k_base":
        encode_with_pattern(options, args, ascii_digits)
    elif mistake == "case_sensitive_contractions" and command == "encode" and options["--encoding"] == "cl100k_base":
        encode_with_pattern(options, args, lambda p: p.replace("'(?i:", "'(?:"))
    elif mistake in ("refuse_only_whole_words", "drop_text_after_last_special", "repeated_special_once") \
            and command == "encode" and options["--encoding"] == "cl100k_base":
        encoding = tiktoken_cli.build_encoding(options["--encoding"], options["--ranks"])
        text = args[0]
        specials = encoding.special_tokens_set
        if options["--allowed-special"] != "all":
            if mistake == "refuse_only_whole_words":
                # Only refuses a special token with whitespace around it.
                found = [word for word in text.split() if word in specials]
            else:
                found = [special for special in specials if special in text]
            if found:
                print(f"disallowed special token: {found[0]}", file=sys.stderr)
                return 1
            print(" ".join(map(str, encoding.encode(text, disallowed_special=()))))
            return 0
        if mistake == "drop_text_after_last_special":
            ends = [m.end() for m in re.finditer("|".join(map(re.escape, specials)), text)]
            if ends:
                text = text[: ends[-1]]
        if mistake == "repeated_special_once":
            text = re.sub(r"(<\|[a-z_]+\|>)\1+", r"\1", text)
        print(" ".join(map(str, encoding.encode(text, allowed_special="all"))))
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
