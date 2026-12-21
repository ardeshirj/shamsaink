#!/bin/sh
# Fetches Blitz into engine/blitz/ (not in git): a clone of DioxusLabs/blitz at the commit we build against, with our
# patches in patches/ applied (line culling, pictures decoded when drawn, list markers on the right of right-to-left
# items, pictures inside an SVG handed over as their files, a span with its own direction isolated). Blitz's latest release, v0.3.0-beta.6, not its main: we move with its releases. And Parley, Blitz's text layout, into engine/parley/ (not in git): its crates.io release, checked against
# Cargo.lock, with patches/parley-*.patch applied (Cargo.toml's [patch.crates-io] points there). Run it once before
# building:
#   engine/fetch-blitz.sh
# Safe to run again: what is already fetched with its patches on is left as it is; anything in another state stops it
# and is left alone.
set -e
cd "$(dirname "$0")"
COMMIT=1c447cb07a60249eeed942f080e6985224ed61ac
PATCHES="patches/blitz-cull-lines.patch patches/blitz-lazy-images.patch patches/blitz-rtl-markers.patch patches/blitz-svg-pictures.patch patches/blitz-bidi-isolate.patch"
# Parley 0.13.0, Blitz v0.3.0-beta.6's, with linebender/parley#907 (a line's trailing space after text of the other
# direction moved to the line's end, UAX #9 rule L1), its source part only, rebased onto 0.13 (out-of-flow boxes are
# their own item kind there). Upstream has the rule since Parley 0.14 (#1000, in place of #907): drop this patch, its
# fetch and [patch.crates-io] once a Blitz release uses Parley 0.14.
PARLEY=0.13.0
PARLEY_SHA256=f00d9e3b12cd601fbd38535b7a8dbc1f761bcc842c4be4803f7ac2d89bb78e01
PARLEY_PATCHES="patches/parley-trailing-whitespace.patch"

if [ -e blitz ]; then
  [ "$(git -C blitz rev-parse HEAD 2>/dev/null)" = $COMMIT ] ||
    { echo "engine/blitz exists but is not Blitz at ${COMMIT%"${COMMIT#???????}"}; move it away and run again" >&2; exit 1; }
  ok=1
  for p in $PATCHES; do
    git -C blitz apply -R --check "../$p" 2>/dev/null || ok=0
  done
  [ $ok = 1 ] && [ -z "$(git -C blitz status --porcelain --untracked-files=no | grep -v '^ M')" ] ||
    { echo "engine/blitz is at the right commit but the patches are not (all) applied, or it has other changes; move it away and run again" >&2; exit 1; }
  echo "engine/blitz is already Blitz at ${COMMIT%"${COMMIT#???????}"} with the patches applied"
else
  git clone -q https://github.com/DioxusLabs/blitz.git blitz.tmp
  git -C blitz.tmp checkout -q $COMMIT
  for p in $PATCHES; do git -C blitz.tmp apply "../$p"; done
  mv blitz.tmp blitz
  echo "engine/blitz: Blitz at ${COMMIT%"${COMMIT#???????}"} with $PATCHES"
fi

if [ -e parley ]; then
  ok=1
  for p in $PARLEY_PATCHES; do
    git apply -R --check --directory=engine/parley "$p" 2>/dev/null || ok=0
  done
  grep -q "^version = \"$PARLEY\"" parley/Cargo.toml 2>/dev/null || ok=0
  [ $ok = 1 ] ||
    { echo "engine/parley exists but is not Parley $PARLEY with the patches applied; move it away and run again" >&2; exit 1; }
  echo "engine/parley is already Parley $PARLEY with the patches applied"
else
  rm -rf parley.tmp && mkdir parley.tmp
  curl -sSfL "https://static.crates.io/crates/parley/parley-$PARLEY.crate" -o parley.tmp/parley.crate
  echo "$PARLEY_SHA256  parley.tmp/parley.crate" | shasum -a 256 -c - >/dev/null ||
    { echo "parley-$PARLEY.crate is not the one in Cargo.lock" >&2; rm -rf parley.tmp; exit 1; }
  tar -xzf parley.tmp/parley.crate -C parley.tmp
  for p in $PARLEY_PATCHES; do git apply --directory=engine/parley.tmp/parley-$PARLEY "$p"; done
  mv "parley.tmp/parley-$PARLEY" parley && rm -rf parley.tmp
  echo "engine/parley: Parley $PARLEY with $PARLEY_PATCHES"
fi
