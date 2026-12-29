#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-0.1.0}"
BUILD_NUMBER="${2:-2}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
DIST="$ROOT/dist"
mkdir -p "$DIST"

echo "1/3 Тесты Go-ядра (миграции, кэш, WebDAV, дубликаты)..."
(cd "$ROOT/core" && go test -race -v ./...)

echo "2/3 Сборка Go-библиотеки для Android (gomobile -> onedisk.aar)..."
mkdir -p "$ROOT/flutter_app/android/app/libs"
if command -v gomobile >/dev/null 2>&1; then
  (cd "$ROOT/core" && gomobile bind -target=android -o "$ROOT/flutter_app/android/app/libs/onedisk.aar" ./pkg/manager)
else
  echo "Предупреждение: gomobile не найден — выполните 'go install golang.org/x/mobile/cmd/gomobile@latest && gomobile init'"
fi

echo "3/3 Сборка Android APK поверх предыдущей версии (build-number=$BUILD_NUMBER)..."
(cd "$ROOT/flutter_app" && flutter build apk --release --build-name="$VERSION" --build-number="$BUILD_NUMBER")
cp "$ROOT/flutter_app/build/app/outputs/flutter-apk/app-release.apk" "$DIST/OneDisk-$VERSION-android.apk"

echo "Готово: $DIST/OneDisk-$VERSION-android.apk"
echo "Важно: подписывайте все релизы одним и тем же keystore, чтобы Android обновлял приложение без потери дисков."
