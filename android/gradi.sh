#!/bin/sh
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 LUXTYUM (luxtyum.si)
#
# Zgradi aplikacijo za Android brez Gradla in brez tujih knjižnic: predogled iz web/ v
# WebAssembly + ena dejavnost z WebView. Potrebno: Go, JDK 17+, Android SDK (ANDROID_HOME)
# s platforms/android-35 in build-tools/35.0.0.
#   android/gradi.sh             → android/izhod/3D-CAD-Preview-<v>-preizkus.apk (ključ za razvoj)
#   KLJUC=pot.jks KLJUC_IME=ime android/gradi.sh   podpis za objavo (gesli vpraša apksigner)
set -e
cd "$(dirname "$0")/.."
sdk=${ANDROID_HOME:-$LOCALAPPDATA/Android/Sdk}
bt=$sdk/build-tools/35.0.0
jar=$sdk/platforms/android-35/android.jar
win=; [ -f "$bt/aapt2.exe" ] && win=1
v=$(sed -n 's/.*version *= *"\([0-9.]*\)".*/\1/p' main.go | head -1)
koda=$(echo "$v" | awk -F. '{print $1*10000+$2*100+$3}')
o=android/izhod
d=$o/delo
rm -rf "$o"
mkdir -p "$d/res" "$d/razredi" "$d/dex" "$d/gen"

web/gradi.sh "$d/assets"
rm "$d/assets/ikona.png" "$d/assets/vzorci/znak-luxtyum.3mf"
cp android/stran/index.html android/stran/aplikacija.js "$d/assets/"

cp -r android/res/. "$d/res/"
mkdir -p "$d/res/drawable-nodpi"
cp docs/slike/ikona.png "$d/res/drawable-nodpi/ikona.png"
"$bt/aapt2" compile --dir "$d/res" -o "$d/res.zip"
"$bt/aapt2" link -o "$d/osnova.apk" -I "$jar" --manifest android/AndroidManifest.xml --java "$d/gen" \
	-A "$d/assets" --min-sdk-version 26 --target-sdk-version 35 --version-code "$koda" --version-name "$v" "$d/res.zip"
javac -Xlint:-options -encoding UTF-8 --release 11 -classpath "$jar" -d "$d/razredi" \
	$(find android/src "$d/gen" -name '*.java')
# d8 in apksigner kličemo kot jar, da skripta v Windows ne potrebuje .bat
java -cp "$bt/lib/d8.jar" com.android.tools.r8.D8 --release --min-api 26 --lib "$jar" --output "$d/dex" \
	$(find "$d/razredi" -name '*.class')
python3 -c 'import sys, zipfile
z = zipfile.ZipFile(sys.argv[1], "a", zipfile.ZIP_DEFLATED)
i = zipfile.ZipInfo("classes.dex", (1980, 1, 1, 0, 0, 0)); i.compress_type = zipfile.ZIP_DEFLATED
z.writestr(i, open(sys.argv[2], "rb").read())' "$d/osnova.apk" "$d/dex/classes.dex"
"$bt/zipalign" -f 4 "$d/osnova.apk" "$d/poravnan.apk"
if [ -n "$KLJUC" ]; then
	apk=$o/3D-CAD-Preview-$v.apk
	java -jar "$bt/lib/apksigner.jar" sign --ks "$KLJUC" --ks-key-alias "$KLJUC_IME" --out "$apk" "$d/poravnan.apk"
else
	apk=$o/3D-CAD-Preview-$v-preizkus.apk
	k=$HOME/.android/debug.keystore # skupni razvojni ključ Android SDK z javnim geslom »android«
	[ -f "$k" ] || { mkdir -p "$HOME/.android"; keytool -genkeypair -keystore "$k" -storepass android -keypass android \
		-alias androiddebugkey -dname "CN=Android Debug,O=Android,C=US" -keyalg RSA -validity 10950; }
	java -jar "$bt/lib/apksigner.jar" sign --ks "$k" --ks-pass pass:android --out "$apk" "$d/poravnan.apk"
fi
java -jar "$bt/lib/apksigner.jar" verify "$apk"
ls -l "$apk"
