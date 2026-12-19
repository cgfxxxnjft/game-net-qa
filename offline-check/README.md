# Match Log Check 1.0

Separate debug APK for Android 8+. No network, VPN, file access or special permissions. No changes to GameNet QA. Use the same device and calendar day per comparison. Paste older reports in the first box and the reports under review in the second. Tap **Check for overlap**. Rotating clears the form. The app keeps no local history.

A row is counted once by its trimmed full text including the clock time. The app subtracts any exact matches in older logs. Markers are raw input counts. Header counts do not represent matches. This cannot reconstruct missing outcomes or diagnose gameplay behavior.

Run bash build.sh in this folder with the workspace SDK and debug keystore. To check the parser independently, run the following after building.

    /workspace/jdk17/bin/java -cp classes org.matchlog.audit.Audit earlier.txt current.txt

The original five v13 reports compared to the same day's v12 reports yielded 275 rows, 32 overlaps and 243 remaining distinct rows. Repeating the v13 batch twice left the distinct count unchanged. No user logs are packaged.
