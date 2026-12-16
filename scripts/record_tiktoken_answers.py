"""Records tiktoken's answers, which the tester's Go port of tiktoken is checked against in its unit tests.

Run it with a Python that has tiktoken and regex installed, from the tester's root:

    python scripts/record_tiktoken_answers.py internal/assets/cl100k_base.tiktoken.gz

It writes internal/testdata/tiktoken_answers.json. The random inputs come from a fixed seed, so running it again
gives the same file unless tiktoken changes.
"""

import base64
import gzip
import json
import random
import sys

import regex
import tiktoken
from tiktoken_ext import openai_public

CL100K_PATTERN = next(
    c for c in openai_public.cl100k_base.__code__.co_consts if isinstance(c, str) and c.startswith("'(?i:")
)
SPECIAL_TOKENS = {"<|endoftext|>": 100257, "<|fim_prefix|>": 100258, "<|fim_middle|>": 100259,
                  "<|fim_suffix|>": 100260, "<|endofprompt|>": 100276}

# Pieces of text that exercise every alternative of both patterns. Every character was in Unicode 9 or earlier.
FRAGMENTS = [
    "hello", "World", "DON", "don", "it", "I", "café", "naïve", "日本", "語", "안녕하세요", "привет", "Ωμέγα", "שלום",
    "'s", "'t", "'re", "'ve", "'m", "'ll", "'d", "'S", "'T", "'RE", "'Ll", "'x", "'",
    "1", "42", "123", "2024", "1234567", "٣٤", "²", "Ⅻ", "½", "0²", " ³", "O'MALLEY", "IT'S", " !", " ...",
    " ", " ", " ", "  ", "   ", "\t", "\n", "\n\n", "\r\n", " \n", "\n ",
    "!", "?", ".", ",", "!!!?", "(", ")", "...", "-", "€", "😉", "👋", "🚀", "#", "$", "\"", "@",
]


# The patterns with one mistake each, which the stages make sure give other tokens than the real ones.
R50K_PATTERN = openai_public.r50k_pat_str


def ascii_digits(pattern):
    pattern = pattern.replace(r"[^\s\p{L}\p{N}]", r"[^\s\p{L}0-9]").replace(r"[^\r\n\p{L}\p{N}]", r"[^\r\n\p{L}0-9]")
    return pattern.replace(r"\p{N}", "[0-9]")


VARIANTS = {
    "r50k_ascii_digits": ascii_digits(R50K_PATTERN),
    "r50k_no_space_before_punctuation": R50K_PATTERN.replace(r" ?[^\s\p{L}\p{N}]++", r"[^\s\p{L}\p{N}]++"),
    "r50k_ignore_case": R50K_PATTERN.replace("'(?:", "'(?i:"),
    "cl100k_ascii_digits": ascii_digits(CL100K_PATTERN),
    "cl100k_match_case": CL100K_PATTERN.replace("'(?i:", "'(?:"),
}
for name, variant in VARIANTS.items():
    assert variant != (CL100K_PATTERN if name.startswith("cl100k") else R50K_PATTERN), name


def random_text(rng):
    return "".join(rng.choice(FRAGMENTS) for _ in range(rng.randint(1, 12)))


def random_vocabulary(rng, word):
    """Single bytes with permuted ranks and random merges, as a tiktoken ranks file could have."""
    order = list(range(256))
    rng.shuffle(order)
    ranks = {bytes([b]): rank for rank, b in enumerate(order)}
    raw = word.encode()
    for _ in range(rng.randint(0, 3 * len(raw))):
        start = rng.randrange(len(raw))
        token = raw[start:start + rng.randint(2, 4)]
        if len(token) >= 2 and token not in ranks:
            ranks[token] = len(ranks)
    return ranks


def main():
    rng = random.Random(20261216)
    with gzip.open(sys.argv[1]) as f:
        cl100k_ranks = {}
        for line in f.read().splitlines():
            token, rank = line.split()
            cl100k_ranks[base64.b64decode(token)] = int(rank)
    cl100k = tiktoken.Encoding("cl100k_base", pat_str=CL100K_PATTERN, mergeable_ranks=cl100k_ranks,
                               special_tokens=SPECIAL_TOKENS)

    texts = [random_text(rng) for _ in range(3000)]
    texts += ["hello world", "today\n \n", "hello world!!!? (안녕하세요!) lol123 😉", "  hello\n\n\n  ", "a \n "]
    splits = [
        {"text": t, "r50k": regex.findall(R50K_PATTERN, t), "cl100k": regex.findall(CL100K_PATTERN, t),
         "variants": {name: regex.findall(variant, t) for name, variant in VARIANTS.items()}}
        for t in texts
    ]
    cl100k_answers = [{"text": t, "tokens": cl100k.encode(t)} for t in texts[:1500]]
    special = []
    for _ in range(200):
        parts = [random_text(rng) if rng.random() < 0.6 else rng.choice(list(SPECIAL_TOKENS)) for _ in range(4)]
        text = "".join(parts)
        special.append({"text": text, "tokens": cl100k.encode(text, allowed_special="all")})

    words = ["".join(rng.choice("abcdeh") for _ in range(rng.randint(1, 12))) for _ in range(600)]
    merges = []
    for word in words:
        ranks = random_vocabulary(rng, word)
        # One piece for the whole word, so this checks merging alone.
        encoding = tiktoken.Encoding("merge", pat_str=r"[a-z]+", mergeable_ranks=ranks, special_tokens={})
        merges.append({
            "vocabulary": {t.hex(): r for t, r in ranks.items() if len(t) > 1},
            "byte_ranks": [ranks[bytes([b])] for b in range(256)],
            "word": word,
            "tokens": encoding.encode(word),
        })

    lossy = []
    for _ in range(3000):
        data = bytes(rng.choice([0x41, 0x80, 0xBF, 0xC2, 0xC3, 0xE0, 0xE6, 0xED, 0x9F, 0xA0, 0xF0, 0xF4, 0x90, 0x8F,
                                 0xFF, 0xC0, 0xF5]) for _ in range(rng.randint(0, 8)))
        lossy.append({"bytes": data.hex(), "text": data.decode("utf-8", errors="replace")})
    # Fixed inputs the stages use: two cut-off characters next to each other give one U+FFFD each.
    for data in [bytes([104, 195, 230, 151, 105])]:
        lossy.append({"bytes": data.hex(), "text": data.decode("utf-8", errors="replace")})

    with open("internal/testdata/tiktoken_answers.json", "w") as f:
        json.dump({"tiktoken_version": tiktoken.__version__, "splits": splits, "cl100k": cl100k_answers,
                   "special": special, "merges": merges, "lossy_utf8": lossy}, f, ensure_ascii=True)


if __name__ == "__main__":
    main()
