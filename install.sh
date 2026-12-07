#!/bin/bash
# Copies dist/gamespaper (made by ./build.sh) to a tablet's AppLoad folder over SSH, then runs the
# helper's self-check on the tablet.
#   ./install.sh [TABLET]            TABLET: an SSH alias or user@address; default root@10.11.99.1,
#                                    the tablet on its USB cable
#   ./install.sh [TABLET] --remove   moves the app folder aside; saved games and settings stay
#   ./install.sh [TABLET] --room HOST:PORT [--room-start URL]
#                                    also sets the game room for linked games (room.json beside the
#                                    saved games): its address, and optionally the switch page button
#                                    that starts it (example: --room 192.0.2.10:8116
#                                    --room-start http://192.0.2.10:8111/do/games/gamesroom)
#   ./install.sh [TABLET] --name NAME [--room-label LABEL]
#                                    playing together: the tablet's name (1 to 12 letters, digits, spaces,
#                                    hyphens; example --name Anna) and the room's name in texts (default
#                                    "the game room"; example --room-label "the box"). Both go into room.json;
#                                    the device key and every setting not named stay as they are.
# It writes one folder (/home/root/xovi/exthome/appload/gamespaper) and restarts nothing.
# An older install is not deleted: it moves to /home/root/appload-retired/gamespaper-<date and time>.
# SSH asks for the root password once (Settings, Help, About, Copyrights and licenses), unless a key is set up.
# Optional: a file tablets.conf beside this script, one line per tablet: "<SSH alias> <Wi-Fi card address>".
# When that file exists, the script writes only to a tablet named in it whose Wi-Fi card has that address.
set -euo pipefail
cd "$(dirname "$0")"
host=root@10.11.99.1 remove= room= start= name= label= want=
usage="usage: ./install.sh [TABLET] [--remove | [--room HOST:PORT [--room-start URL]] [--name NAME] [--room-label LABEL]]"
for a in "$@"; do
  if [ -n "$want" ]; then
    printf -v "$want" '%s' "$a"; want=; continue
  fi
  case "$a" in
    --remove) remove=1 ;;
    --room) want=room ;;
    --room-start) want=start ;;
    --name) want=name ;;
    --room-label) want=label ;;
    -*) echo "Unknown option: $a ($usage)" >&2; exit 2 ;;
    *) host=$a ;;
  esac
done
[ -z "$want" ] || { echo "--$want needs a value ($usage)" >&2; exit 2; }
[ -z "$start" ] || [ -n "$room" ] || { echo "--room-start needs --room ($usage)" >&2; exit 2; }
# Plain characters only: the values go into a JSON file on the tablet. The helper checks them again.
[[ -z "$room" || "$room" =~ ^[A-Za-z0-9.-]{1,63}:[0-9]{1,5}$ ]] \
  || { echo "--room wants HOST:PORT, for example 192.0.2.10:8116" >&2; exit 2; }
[[ -z "$start" || "$start" =~ ^http://[A-Za-z0-9.-]{1,63}(:[0-9]{1,5})?/[A-Za-z0-9/._-]{0,100}$ ]] \
  || { echo "--room-start wants a plain http address, for example http://192.0.2.10:8111/do/games/gamesroom" >&2; exit 2; }
namere='^[[:alnum:]]+([ -][[:alnum:]]+)*$' labelre='^[[:alnum:]][[:alnum:] .-]*$'
[[ -z "$name" || ( ${#name} -le 12 && "$name" =~ $namere ) ]] \
  || { echo "--name wants 1 to 12 letters, digits, spaces or hyphens, for example Anna" >&2; exit 2; }
[[ -z "$label" || ( ${#label} -le 30 && "$label" =~ $labelre ) ]] \
  || { echo "--room-label wants 1 to 30 letters, digits, spaces, dots or hyphens, for example \"the box\"" >&2; exit 2; }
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
# The archive names root as the owner, and no file stays writable by group or others on the tablet.
tar --owner=0 --group=0 --numeric-owner -cf - -C dist $id | tablet "rm -rf $dir.new && mkdir $dir.new && tar xf - -C $dir.new \
  && chmod -R go-w $dir.new/$id && chmod 755 $dir.new/$id/backend/entry \
  && if [ -d $dir ]; then mkdir -p /home/root/appload-retired && mv $dir $retired; fi && mv $dir.new/$id $dir && rmdir $dir.new"
# The check: the manifest names this app, and the helper starts, saves and loads every game on this processor.
tablet "grep -q '\"id\":\"$id\"' $dir/manifest.json && $dir/backend/entry --check" \
  || { echo "The check failed on $host: look at $dir." >&2; exit 1; }
tablet "test -d $retired" 2>/dev/null && echo "The old install is in $retired."
# The helper changes room.json itself: it checks every value again and keeps the device key.
sets=
[ -z "$room" ] || sets+=" 'room=$room'"
[ -z "$start" ] || sets+=" 'start=$start'"
[ -z "$name" ] || sets+=" 'name=$name'"
[ -z "$label" ] || sets+=" 'label=$label'"
if [ -n "$sets" ]; then
  tablet "umask 077 && mkdir -p $data && $dir/backend/entry --set $data$sets" \
    || { echo "The settings were not written on $host." >&2; exit 1; }
  echo "Settings set on $host.${room:+ Game room: $room${start:+ (started by $start)}.}${name:+ Name: $name.}${label:+ Room label: $label.}"
fi
echo "Installed on $host. On the tablet: AppLoad, tap its reload button once, then Games."
