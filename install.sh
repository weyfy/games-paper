#!/bin/bash
# Copies dist/gamespaper (made by ./build.sh) to a tablet's AppLoad folder over SSH, then runs the
# helper's self-check on the tablet.
#   ./install.sh [TABLET]            TABLET: an SSH alias or user@address; default root@10.11.99.1,
#                                    the tablet on its USB cable
#   ./install.sh [TABLET] --remove   moves the app folder aside; saved games and settings stay
# It writes one folder (/home/root/xovi/exthome/appload/gamespaper) and restarts nothing.
# An older install is not deleted: it moves to /home/root/appload-retired/gamespaper-<date and time>.
# SSH asks for the root password once (Settings, Help, About, Copyrights and licenses), unless a key is set up.
# Optional: a file tablets.conf beside this script, one line per tablet: "<SSH alias> <Wi-Fi card address>".
# When that file exists, the script writes only to a tablet named in it whose Wi-Fi card has that address.
set -euo pipefail
cd "$(dirname "$0")"
host=root@10.11.99.1 remove=
for a in "$@"; do
  case "$a" in
    --remove) remove=1 ;;
    -*) echo "Unknown option: $a (usage: ./install.sh [TABLET] [--remove])" >&2; exit 2 ;;
    *) host=$a ;;
  esac
done
mac=
if [ -f tablets.conf ]; then
  mac=$(awk -v h="$host" '!/^#/ && $1 == h {print $2}' tablets.conf)
  [ -n "$mac" ] || { echo "Unknown tablet: $host (tablets.conf names: $(awk '!/^#/ && NF {printf "%s ", $1}' tablets.conf))" >&2; exit 2; }
fi
if [ -z "$remove" ]; then
  [ -x dist/gamespaper/backend/entry ] || { echo "Run ./build.sh first." >&2; exit 1; }
  file dist/gamespaper/backend/entry | grep -q aarch64 || { echo "dist/gamespaper is not the tablet build: run ./build.sh without pc." >&2; exit 1; }
fi
# One SSH connection for all steps, so a password is asked only once.
sock=$(mktemp -d)
trap 'ssh -o ControlPath="$sock/c" -O exit "$host" >/dev/null 2>&1 || true; rm -rf "$sock"' EXIT
tablet() { ssh -o ControlMaster=auto -o ControlPath="$sock/c" -o ControlPersist=120 "$host" "$1"; }
id=gamespaper
dir=/home/root/xovi/exthome/appload/$id
data=/home/root/.local/share/$id
retired=/home/root/appload-retired/$id-$(date -u +%Y-%m-%d-%H%M)
tablet "test -d /home/root/xovi/exthome/appload" \
  || { echo "$host has no AppLoad folder (/home/root/xovi/exthome/appload): install xovi and AppLoad first." >&2; exit 1; }
if [ -n "$mac" ]; then
  seen=$(tablet "cat /sys/class/net/wlan0/address")
  [ "$seen" = "$mac" ] || { echo "$host is not the tablet expected (Wi-Fi card $seen, wanted $mac). Nothing written." >&2; exit 1; }
fi
if [ -n "$remove" ]; then
  tablet "test -d $dir || { echo 'Games is not installed.' >&2; exit 1; }; mkdir -p /home/root/appload-retired && mv $dir $retired && rm -rf $dir.new"
  echo "Removed from $host; the folder is in $retired. On the tablet: AppLoad, tap its reload button once."
  echo "To bring it back: ssh $host 'mv $retired $dir', then reload AppLoad."
  echo "Saved games stay in $data, screen settings in /home/root/.config/$id."
  echo "To delete them too: ssh $host 'rm -rf $data /home/root/.config/$id'"
  exit 0
fi
tar cf - -C dist $id | tablet "rm -rf $dir.new && mkdir $dir.new && tar xf - -C $dir.new && chmod 755 $dir.new/$id/backend/entry \
  && if [ -d $dir ]; then mkdir -p /home/root/appload-retired && mv $dir $retired; fi && mv $dir.new/$id $dir && rmdir $dir.new"
# The check: the manifest names this app, and the helper starts, saves and loads every game on this processor.
tablet "grep -q '\"id\":\"$id\"' $dir/manifest.json && $dir/backend/entry --check" \
  || { echo "The check failed on $host: look at $dir." >&2; exit 1; }
tablet "test -d $retired" 2>/dev/null && echo "The old install is in $retired."
echo "Installed on $host. On the tablet: AppLoad, tap its reload button once, then Games."
