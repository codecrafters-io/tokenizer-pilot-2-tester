# The image the tester's own tests run in. pass_all runs the real product, tiktoken, so it's installed here.
FROM golang:1.24.2-bookworm

ENV DEBIAN_FRONTEND=noninteractive
RUN sed -i 's|http://deb.debian.org|https://deb.debian.org|g' /etc/apt/sources.list.d/debian.sources
RUN apt-get update && apt-get install -y --no-install-recommends make git ca-certificates python3 python3-pip \
    && rm -rf /var/lib/apt/lists/*

# The version the recorded fixtures and internal/testdata/tiktoken_answers.json come from.
RUN pip3 install --no-cache-dir --break-system-packages tiktoken==0.14.0 regex

WORKDIR /home/runner/work/tokenizer-pilot-2-tester/tokenizer-pilot-2-tester
