# Rust, its 32-bit ARM (ARMv7, musl: static) and arm64 targets, zig as the cross C compiler and linker, and Go (for
# a Go program calling Rust through cgo). Image: eink-rust.
FROM golang:1.27.4-bookworm AS go
FROM rust:1.95-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends xz-utils file time fonts-dejavu-core \
    && rm -rf /var/lib/apt/lists/*
RUN rustup target add armv7-unknown-linux-musleabihf aarch64-unknown-linux-musl
# zig 0.15.2, checked against ziglang.org/download/index.json's sha256 (review R14: it links the packages' binary)
ARG ZIG=0.15.2
RUN case $(uname -m) in \
      aarch64) sum=958ed7d1e00d0ea76590d27666efbf7a932281b3d7ba0c6b01b0ff26498f667f ;; \
      x86_64) sum=02aa270f183da276e5b5920b1dac44a63f1a49e55050ebde3aecc9eb82f93239 ;; \
    esac \
    && curl -fsSL -o /tmp/zig.tar.xz https://ziglang.org/download/$ZIG/zig-$(uname -m)-linux-$ZIG.tar.xz \
    && echo "$sum  /tmp/zig.tar.xz" | sha256sum -c - && tar -xJf /tmp/zig.tar.xz -C /opt && rm /tmp/zig.tar.xz \
    && ln -s /opt/zig-$(uname -m)-linux-$ZIG/zig /usr/local/bin/zig && zig version
COPY --from=go /usr/local/go /usr/local/go
ENV PATH=/usr/local/go/bin:$PATH CARGO_HOME=/cargo
