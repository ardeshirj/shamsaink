#!/bin/sh
# A device's package (BRAND: kobo, the default, or kindle), out/release/shamsaink-VERSION-BRAND.tgz and its .sha256.
#
# The Kindle's: paths from the root of its USB drive (/mnt/us on the Kindle), unpacked onto it as they are, over USB
# (install.sh) or SSH: shamsaink/ (the reader, launch.sh, fonts, licences, VERSION, the guide, books/ and sleep/ empty) and
# documents/ShamsaInk.sh (the scriptlet, ShamsaInk in the Kindle's library, its cover in it: reader/kindle/scriptlet.sh).
#
# The Kobo's (firmware 5.x/6.x since 0.2.0-beta): one .tgz whose paths start at the Kobo's root (./mnt/onboard/...),
# installed two ways, the same file:
#   - over USB, by anyone: install.sh copies .adds/shamsaink onto the Kobo's drive and the launcher in it,
#     launcher/Kobo.tgz, to .kobo/Kobo.tgz, which the firmware unpacks under /usr/local/Kobo at its restart
#   - over SSH: unpacked beside the reader and moved in, the launcher put in imageformats/ (reader/kobo/install.sh,
#     make kobo-package-install, make kobo-release-install)
# In it: the reader, launch.sh and fonts in .adds/shamsaink, the fonts' and our licences, the third-party licences of what
# is built into the reader (reader/scripts/licenses.sh), VERSION, the getting-started
# guide beside the reader (reader/scripts/welcome.sh; the reader copies it into books/ on its first start only,
# library.Welcome, so an upgrade does not bring back a guide that was removed), and the launcher
# (reader/kobo/launcher, out/kobo/Kobo.tgz: make kobo-launcher). The fonts' licences are .md: Kobo's firmware 6 turns
# every .txt file it finds into an EPUB beside it (2026-11-11); the Kindle's the same, one package's shape. Never what the reader makes or reads (settings.json, places, highlights,
# cache/, logs/, books/, sleep/): an upgrade leaves them as they are. books/ and sleep/ are there as empty folders.
# GNU tar (in Docker on the Mac, `make kobo-package`; native on CI), owned by root, no macOS extras.
# Run from the repository's root once reader/out/shamsaink is built.
#   VERSION  the version, as built into the binary (v0.0.1, or git's description on the Mac)
#   OUT      the folder the package and its checksum go to (out/release)
#
#   BRAND    kobo (the default) or kindle
#
#     VERSION=v0.0.1 sh reader/scripts/package.sh   ->   out/release/shamsaink-v0.0.1-kobo.tgz and .sha256
#     VERSION=v0.0.1 BRAND=kindle sh reader/scripts/package.sh   ->   out/release/shamsaink-v0.0.1-kindle.tgz
set -e
cd "$(dirname "$0")/../.."
: "${VERSION:?VERSION is needed}"
OUT=${OUT:-out/release}
BRAND=${BRAND:-kobo}
[ -f reader/out/shamsaink ] || { echo "reader/out/shamsaink is not built: make reader" >&2; exit 1; }
[ -f reader/out/welcome/getting-started.epub ] || { echo "the guide is not built: make welcome" >&2; exit 1; }
[ -f out/licenses/THIRD-PARTY-LICENSES.md ] || { echo "the third-party licences are not made: make licenses" >&2; exit 1; }
[ "${BRAND:-kobo}" != kobo ] || [ -f out/kobo/Kobo.tgz ] || { echo "the launcher is not built: make kobo-launcher" >&2; exit 1; }
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
case $BRAND in
  kobo) root=./mnt; d=$stage/mnt/onboard/.adds/shamsaink ;;
  kindle) root="./shamsaink ./documents"; d=$stage/shamsaink ;;
  *) echo "BRAND is kobo or kindle, not $BRAND" >&2; exit 1 ;;
esac
mkdir -p "$d/fonts" "$d/licenses" "$d/books" "$d/sleep"
cp reader/out/welcome/getting-started.epub "$d/"
cp reader/out/shamsaink reader/$BRAND/launch.sh reader/launch-common.sh "$d/"
cp reader/fonts/*.ttf "$d/fonts/"
for f in reader/fonts/LICENSE-*.txt; do cp "$f" "$d/licenses/$(basename "$f" .txt).md"; done
cp LICENSE NOTICE BRAND.md "$d/licenses/"
# every library built into the reader, with its licence (reader/scripts/licenses.sh)
cp out/licenses/THIRD-PARTY-LICENSES.md "$d/licenses/"
echo "$VERSION" > "$d/VERSION"
chmod 755 "$d/shamsaink" "$d/launch.sh"
if [ "$BRAND" = kobo ]; then
  mkdir -p "$d/launcher"
  cp out/kobo/Kobo.tgz "$d/launcher/Kobo.tgz"
  # the launcher adapts NickelModManager's code (MIT): its notice goes with it
  cp reader/kobo/launcher/LICENSE-NickelModManager.txt "$d/licenses/LICENSE-NickelModManager.md"
else
  mkdir -p "$stage/documents"
  sh reader/kindle/scriptlet.sh > "$stage/documents/ShamsaInk.sh"
fi
mkdir -p "$OUT"
pkg=$OUT/shamsaink-$VERSION-$BRAND.tgz
# the files in a fixed order, owned by root, dated by the commit: the same build packs to the same bytes
when=$(git -c safe.directory='*' log -1 --format=%cI 2>/dev/null || date -u +%Y-%m-%dT%H:%M:%SZ)
# shellcheck disable=SC2086 # root: one or two paths
tar -C "$stage" --sort=name --owner=0 --group=0 --numeric-owner --mtime="$when" -czf "$pkg" $root
(cd "$OUT" && sha256sum "$(basename "$pkg")" > "$(basename "$pkg").sha256")
echo "$pkg ($(wc -c < "$pkg" | tr -d ' ') bytes):"
tar -tzvf "$pkg" | awk '{print "  " $3 "\t" $6}'
