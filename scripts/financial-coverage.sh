#!/usr/bin/env bash
set -euo pipefail

profiles=$(mktemp -d)
trap 'rm -f "$profiles/unit.out" "$profiles/sql.out"; rmdir "$profiles"' EXIT

units=(./support/{money,documents,statements,tax/{countries/de,countries/de/{accounting,vatreport,xinvoice},decimal,documents,inventory,reports,countries/cz/{incometax,vat}}})
queries=./support/reportquery
go test -count=1 -covermode=set -coverprofile="$profiles/unit.out" "${units[@]}"
go test -count=1 -covermode=set -coverpkg="$queries" -coverprofile="$profiles/sql.out" \
  ./tests/feature -run 'Report|Ranking|Turnover|Goal|OnlyNonDeductibleInputVat|IncomeTaxEstimate|PaidInvoice|Dashboard'

awk -v packages="${units[*]} $queries" '
BEGIN {
  count = split(packages, paths, " ")
  for (i = 1; i <= count; i++) {
    sub(/^\./, "app", paths[i])
    required[paths[i]] = 1
  }
}
/^app\/support\// {
  pkg = $1
  sub("/[^/]+$", "", pkg)
  total[pkg] += $2
  if ($2 && !$3) {
    print "Uncovered statements:", $1
    failed = 1
  }
}
END {
  for (pkg in required) {
    if (!total[pkg]) {
      print "Missing coverage:", pkg
      failed = 1
    }
  }
  exit failed
}' "$profiles/unit.out" "$profiles/sql.out"
