#!/bin/bash
set -eu
export JAVA_HOME=/workspace/jdk17
sdk=/workspace/sdk
export PATH="$JAVA_HOME/bin:$sdk/build-tools/35.0.0:$PATH"
jar=$sdk/platforms/android-35/android.jar
mkdir -p classes dex
javac --release 8 -cp "$jar" -d classes *.java
d8 --min-api 26 --lib "$jar" --output dex classes/org/matchlog/audit/*.class
aapt2 link -I "$jar" --manifest AndroidManifest.xml -o raw.apk
(cd dex && zip -q ../raw.apk classes.dex)
zipalign -f 4 raw.apk aligned.apk
apksigner sign --ks /workspace/.android/debug.keystore --ks-pass pass:android --out MatchLogCheck.apk aligned.apk
apksigner verify --verbose MatchLogCheck.apk
aapt dump badging MatchLogCheck.apk | head -10
