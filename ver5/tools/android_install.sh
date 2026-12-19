#!/bin/sh
# Installs the APK on every connected Android device once (make android-install): a phone that adb lists twice
# (wireless by IP and by its mDNS pairing name) gets it once, by its hardware serial. ANDROID_SERIAL picks one device.
#   tools/android_install.sh <adb> <apk>
adb=$1
apk=$2
if [ -n "$ANDROID_SERIAL" ]; then
	exec "$adb" -s "$ANDROID_SERIAL" install -r --no-incremental "$apk"
fi
seen=" "
done_any=0
failed=0
for conn in $("$adb" devices | awk 'NR > 1 && $2 == "device" { print $1 }'); do
	hw=$("$adb" -s "$conn" shell getprop ro.serialno 2>/dev/null | tr -d '\r')
	[ -n "$hw" ] || hw=$conn
	case "$seen" in *" $hw "*) echo "skip $conn (same device as before: $hw)"; continue ;; esac
	seen="$seen$hw "
	if "$adb" -s "$conn" install -r --no-incremental "$apk"; then
		echo "installed on $conn ($hw)"
		done_any=1
	else
		echo "FAILED on $conn ($hw)"
		failed=1
	fi
done
if [ $done_any = 0 ] && [ $failed = 0 ]; then
	echo "no device connected" >&2
	exit 1
fi
exit $failed
