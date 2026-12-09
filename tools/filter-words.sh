#!/bin/bash
# Makes the ten word lists of games/wordlists/ from their sources, so that one run gives the files in the
# repository byte for byte: the answers de.txt and en.txt, and the check lists of five letters check-de.txt and
# check-en.txt, of four letters check-de-four.txt and check-en-four.txt, of six letters check-de-six.txt and
# check-en-six.txt, and the lists of Crossword tiles tiles-de.txt and tiles-en.txt (games/wordlists/README.md).
# Runs at development time, never on the tablet.
#
#   tools/filter-words.sh SOURCES           writes the ten lists
#   tools/filter-words.sh --check SOURCES   writes nothing; says per list whether a run gives the same bytes
#
# It downloads nothing. SOURCES is a folder that holds these files (README.md says where each comes from):
#   scribble-de, scribble-en_us   Scribble.rs internal/game/words/de and en_us, commit 1bda7ed8 (pinned below)
#   ngerman                       Debian wngerman: /usr/share/dict/ngerman (pinned below)
#   american-english              Debian wamerican: /usr/share/dict/american-english (pinned below)
#   american-english-large        Debian wamerican-large 2020.12.07-4: /usr/share/dict/american-english-large (pinned)
#   german-wordlist               enz/german-wordlist, commit 1071d87d, the file `words` (pinned below)
# Every source is pinned by its sha256 (below). A missing source, or one with other bytes, stops the run before
# a list changes.
#
# The steps (LC_ALL=C.UTF-8, so sort goes by code point):
#   Answers (de.txt, en.txt)
#     1. Scribble's lines of plain lowercase letters (German also ä, ö, ü, ß); sorted, doubles dropped.
#     2. A word stays if the spelling list holds it. German: ngerman in any case, but only A to Z are lowered,
#        as mawk's tolower did on the first run (2026-12-06). English: only american-english entries without
#        capitals (names start with a capital).
#     3. deny.txt drops its words ("de:word", "en:word").
#     4. German only (2026-12-07): a word stays if german-wordlist holds it in any case (fully lowered).
#   Check lists (check-de.txt, check-en.txt: five letters, 2026-12-07; -four and -six: 2026-12-08)
#     German: german-wordlist, every word fully lowered; words of exactly n letters of a to z, ä, ö, ü, ß.
#     English: american-english-large, lines of exactly n letters a to z (this drops names and signs).
#     Both sorted, doubles dropped, deny.txt's words dropped.
#   Crossword tiles (tiles-de.txt, tiles-en.txt: 2026-12-09)
#     German: german-wordlist, every word fully lowered, ß written ss; words of 2 to 13 letters of a to z, ä, ö, ü.
#     English: american-english-large, lines of 2 to 13 letters a to z. A word of two or three letters stays only
#     if american-english holds it too and short-en.txt (written by hand) holds it. Of four letters or more, roman
#     numerals go (letters i, v, x, l, c, d, m only), but for a few words named below, and the abbreviations of
#     abbrev-en.txt (written by hand) go (2026-12-09, second cut).
#     Both sorted, doubles dropped, deny.txt's words dropped.
set -euo pipefail
export LC_ALL=C.UTF-8
check=false
if [ "${1:-}" = "--check" ]; then check=true; shift; fi
src=${1:-}
if [ -z "$src" ] || [ ! -d "$src" ]; then
  echo "usage: tools/filter-words.sh [--check] SOURCES   (a folder with the source files; see the head of this file)" >&2
  exit 2
fi
src=$(cd "$src" && pwd)
cd "$(dirname "$0")/../games/wordlists"

declare -A pinned=(
  [scribble-de]=c10dd0a8271501df0dfcf5e0962347752b16bcb72fa0b312fc43443eb572215f
  [scribble-en_us]=ebf09ea805c4a12305d27d27672cc9c469f2f1ed92730bf1aeca63376685e477
  [german-wordlist]=20095928ca70974fb5d86e44f10181cee16e2831b0d4b1a4ddd12c261aebc5e9
  [ngerman]=4864ca7300aae638c611114092ed566ba232b35e42280fcfb5509c5d121b307d
  [american-english]=9e66281f7e51445eab6857488ff6e3d768afffadb7fb1adbef5e4617bee4a53b
  [american-english-large]=9ee3f26881da2cc824c856dbfff3a7c69da492c8b26761e8445361727fe67ad8
)
missing=0
for f in scribble-de scribble-en_us ngerman american-english american-english-large german-wordlist; do
  if [ ! -f "$src/$f" ]; then
    echo "missing source: $src/$f" >&2; missing=1; continue
  fi
  sum=$(sha256sum "$src/$f" | cut -c1-64)
  if [ -n "${pinned[$f]:-}" ] && [ "$sum" != "${pinned[$f]}" ]; then
    echo "other bytes than pinned: $f ($sum)" >&2; missing=1
  fi
  [ -n "${pinned[$f]:-}" ] || echo "source $f: sha256 $sum"
done
[ "$missing" = 0 ] || { echo "no list changed; see games/wordlists/README.md for the sources" >&2; exit 2; }

out=$(mktemp -d "${TMPDIR:-/tmp}/filter-words.XXXXXX")
trap 'rm -rf "$out"' EXIT

# keep_in MODE DICT: prints the lines of stdin that DICT holds. MODE ascii: DICT lowered A to Z only;
# lower: only DICT entries without a capital A to Z; any: both sides fully lowered.
keep_in() {
  perl -CSD -e '
    my ($mode, $dict) = @ARGV; my %d;
    open(my $f, "<:encoding(UTF-8)", $dict) or die "$dict: $!\n";
    while (my $w = <$f>) {
      chomp $w;
      if ($mode eq "ascii") { $w =~ tr/A-Z/a-z/ }
      elsif ($mode eq "lower") { next if $w =~ /[A-Z]/ }
      else { $w = lc $w }
      $d{$w} = 1;
    }
    while (my $l = <STDIN>) { chomp $l; print "$l\n" if $d{$mode eq "any" ? lc $l : $l} }' "$1" "$2"
}
# deny LANG: drops the words deny.txt names for LANG. A line "LANG:rot13:word" holds its word turned by 13 letters.
deny_words() {
  grep "^$1:" deny.txt | cut -d: -f2- | while IFS= read -r w; do
    case $w in
      rot13:*) printf '%s\n' "${w#rot13:}" | tr 'a-z' 'n-za-m' ;;
      *) printf '%s\n' "$w" ;;
    esac
  done
}
deny() { grep -vxF -f <(deny_words "$1") || true; }

grep -xE '[a-zäöüß]+' "$src/scribble-de" | sort -u | keep_in ascii "$src/ngerman" | deny de \
  | keep_in any "$src/german-wordlist" > "$out/de.txt"
grep -xE '[a-z]+' "$src/scribble-en_us" | sort -u | keep_in lower "$src/american-english" | deny en > "$out/en.txt"
# check NAME N: the check lists of N letters. The file names hold no digit (the export's word-list rule).
check() {
  perl -CSD -Mutf8 -ne 'chomp; $_ = lc; print "$_\n" if /^[a-zäöüß]{'"$2"'}$/' < "$src/german-wordlist" | sort -u \
    | deny de > "$out/check-de$1.txt"
  grep -xE "[a-z]{$2}" "$src/american-english-large" | sort -u | deny en > "$out/check-en$1.txt"
}
check "" 5
check -four 4
check -six 6

# The lists of Crossword tiles. German has no ß on a tile: ß is written ss (as in capitals), so "straße" is "strasse".
# Each tiles list starts with a header of "#" lines: it is a changed cut of its source, and what was cut (the SCOWL
# notice asks a changed copy to say so). wordlists.TileList leaves the header out.
cat > "$out/tiles-de.txt" <<'HEAD'
# Crossword tiles, German. A changed cut of german-wordlist (CC0 1.0, LICENSE-german-wordlist), not the original
# list: every word lowered, ß written ss; kept only words of 2 to 13 letters of a to z, ä, ö, ü; sorted, doubles
# dropped; the words of deny.txt dropped. Made by tools/filter-words.sh; README.md says how and when.
HEAD
perl -CSD -Mutf8 -ne 'chomp; $_ = lc; s/ß/ss/g; print "$_\n" if /^[a-zäöü]{2,13}$/' < "$src/german-wordlist" \
  | sort -u | deny de >> "$out/tiles-de.txt"
cat > "$out/tiles-en.txt" <<'HEAD'
# Crossword tiles, English. A changed cut of SCOWL (american-english-large, with american-english for the words of
# two and three letters; the SCOWL licence and its notices are in LICENSE-scowl), not the original list: kept only
# lines of 2 to 13 lowercase letters a to z; a word of two or three letters only if both lists and short-en.txt
# hold it; roman numerals of four letters or more and the abbreviations of abbrev-en.txt dropped; sorted, doubles
# dropped; the words of deny.txt dropped. Made by tools/filter-words.sh; README.md says how and when.
HEAD
# English, words of four letters or more: roman numerals go (every word of the letters i, v, x, l, c, d, m only),
# except the words below, each held by american-english (checked: the run stops if one is not); and the
# abbreviations of abbrev-en.txt go.
roman_words="civic civil dill livid mild mill mimic vivid"
grep -xE '[a-z]{2,13}' "$src/american-english-large" | sort -u \
  | perl -e '
    my %small; my %hand; my %abbr; my %roman = map { $_ => 1 } split / /, $ARGV[3];
    open(my $f, "<", $ARGV[0]) or die "$ARGV[0]: $!\n"; while (<$f>) { chomp; $small{$_} = 1 }
    open($f, "<", $ARGV[1]) or die "$ARGV[1]: $!\n"; while (<$f>) { chomp; $hand{$_} = 1 unless /^#/ }
    open($f, "<", $ARGV[2]) or die "$ARGV[2]: $!\n"; while (<$f>) { chomp; $abbr{$_} = 1 unless /^#/ }
    for (keys %roman) { $small{$_} or die "roman_words: $_ is not in american-english\n" }
    while (my $w = <STDIN>) {
      chomp $w;
      next if length($w) <= 3 && !($small{$w} && $hand{$w});
      next if length($w) >= 4 && $w =~ /^[ivxlcdm]+$/ && !$roman{$w};
      next if $abbr{$w};
      print "$w\n";
    }' "$src/american-english" short-en.txt abbrev-en.txt "$roman_words" | deny en >> "$out/tiles-en.txt"

for f in de.txt en.txt check-de.txt check-en.txt check-de-four.txt check-en-four.txt check-de-six.txt check-en-six.txt \
  tiles-de.txt tiles-en.txt; do
  if cmp -s "$out/$f" "$f"; then same="same bytes"; else same="DIFFERENT"; fi
  if [ -f "$f" ]; then was=$(grep -vc "^#" "$f"); else was="no file"; fi
  echo "$f: $was -> $(grep -vc "^#" "$out/$f") words, $same"
  $check || cp "$out/$f" "$f"
done
