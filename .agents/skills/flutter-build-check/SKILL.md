---
name: flutter-build-check
description: >-
  Pre-release checks and builds for the Flutter apps on Android and iOS: format, analyze, tests,
  version, permissions and config audit, secrets scan, toolchain, then APK/AAB/IPA builds.
  Use before building a release or a QA build of POS, KDS, or ESS.
---

# Flutter Build & Release Check

Releases, signing, and store uploads need the user's go-ahead (`tooling.md`). iOS builds need macOS with Xcode.

## 1. Quality
In the app and every package it depends on:
```bash
dart format --output=none --set-exit-if-changed .
flutter analyze
flutter test
```

## 2. Audit
- `pubspec.yaml`: `version` (`name+build`) bumped intentionally; no unused dependencies or assets.
- Android: `AndroidManifest.xml` permissions each justified; `applicationId` and label correct.
- iOS: `Info.plist` usage descriptions present for every permission (local network, camera, location); bundle id and display name correct.
- No secrets in `lib/`, `android/`, `ios/`, or committed `--dart-define` files.
- `MockFlags` all `false` for a release build.
- **POS compatibility:** the Go upload endpoints accept this version and the previous one (`api-contract.md`).

## 3. Toolchain
`flutter doctor` clean for the target platforms; Flutter version matches `.fvmrc` / `mise`.

## 4. Build
```bash
# Android
flutter build apk --release            # sideload / MDM
flutter build appbundle --release      # Play Store
# iOS
flutter build ipa --release            # TestFlight / App Store / MDM
```
Pass environment with `--dart-define-from-file=<env file>`. Report the exact command, outcome, and artifact paths.
