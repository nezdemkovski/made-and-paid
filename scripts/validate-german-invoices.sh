#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
work=$(mktemp -d)
work=$(cd "$work" && pwd)
trap 'rm -rf "$work"' EXIT
mkdir "$work/files"
GERMAN_VALIDATION_DIR="$work/files" go test -count=1 -run '^TestGermanInvoiceValidationFiles$' ./tests/feature
cd "$work"

download() {
  curl --proto '=https' -fsSL --retry 3 "$1" -o "$2"
  echo "$3  $2" | shasum -a 256 -c -
}

download https://github.com/itplr-kosit/validator/releases/download/v1.6.3/validator-1.6.3-standalone.jar \
  kosit.jar 799e64befca97d4080e03608c80b85dd5a5ecc5f4ae4f35d1116ec2855b9a7c9
download https://github.com/itplr-kosit/validator-configuration-xrechnung/releases/download/v2026-08-31/xrechnung-3.0.2-validator-configuration-2026-08-31.zip \
  rules.zip 2530cd107c414511c5d0462ec10f886910395abfca820db82e83d70bf01221a8
download https://repo.maven.apache.org/maven2/org/mustangproject/Mustang-CLI/2.27.0/Mustang-CLI-2.27.0.jar \
  mustang.jar b1e6b4acc5ff0ea9458d3c57f21291f2614560a10e9ac9bb47df826b5b7641b0
unzip -q rules.zip -d rules
python3 "$root/scripts/check-german-invoices.py"
