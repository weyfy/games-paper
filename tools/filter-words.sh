#!/bin/bash
# Keeps only the words of games/wordlists/{de,en}.txt that a spelling list also holds. This drops names
# and brands from the drawing-game lists. Runs once at development time, never on the tablet.
# German: Debian's wngerman (GPL-2+), any case, since German nouns start with a capital.
# English: Debian's wamerican (SCOWL, MIT-like), lowercase entries only, since names start with a capital.
# The container fetches the two packages from Debian; the word lists stay on this machine.
# Then the deny list (games/wordlists/deny.txt: rude or dark words, "de:word" or "en:word") drops its words.
set -euo pipefail
cd "$(dirname "$0")/../games/wordlists"
before_de=$(wc -l < de.txt) before_en=$(wc -l < en.txt)
nice -n 19 docker run --rm -u 0 -v "$PWD:/w" -w /w debian:trixie sh -c '
  apt-get -qq update >/dev/null && apt-get -qq install -y wngerman wamerican >/dev/null 2>&1
  LC_ALL=C.UTF-8 awk "NR==FNR { d[tolower(\$0)] = 1; next } d[\$0]" /usr/share/dict/ngerman de.txt > de.new
  LC_ALL=C.UTF-8 awk "NR==FNR { if (\$0 == tolower(\$0)) d[\$0] = 1; next } d[\$0]" /usr/share/dict/american-english en.txt > en.new
  chown '"$(id -u):$(id -g)"' de.new en.new'
mv de.new de.txt && mv en.new en.txt
for lang in de en; do
  grep "^$lang:" deny.txt | cut -d: -f2 | grep -vxF -f - "$lang.txt" > "$lang.new" || true
  mv "$lang.new" "$lang.txt"
done
echo "de: $before_de -> $(wc -l < de.txt)   en: $before_en -> $(wc -l < en.txt)"
