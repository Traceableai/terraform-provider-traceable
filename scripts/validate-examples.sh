#!/usr/bin/env bash
# Runs `terraform validate` on every example under examples/ against the
# locally built provider (no credentials or network calls to Traceable needed).
# Catches schema/validator errors such as bad enum values or duration formats.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TF="${TF_BIN:-terraform}"
WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT

go build -o "$WORK/bin/terraform-provider-traceable" "$ROOT"

cat > "$WORK/dev.tfrc" <<EOF
provider_installation {
  dev_overrides {
    "registry.terraform.io/traceableai/traceable" = "$WORK/bin"
  }
  direct {}
}
EOF
export TF_CLI_CONFIG_FILE="$WORK/dev.tfrc"

fail=0
for dir in "$ROOT"/examples/resources/*/ "$ROOT"/examples/data-sources/*/; do
  [ -d "$dir" ] || continue
  ls "$dir"/*.tf >/dev/null 2>&1 || continue
  name="$(basename "$dir")"
  case_dir="$WORK/cases/$name"
  mkdir -p "$case_dir"
  cp "$dir"/*.tf "$case_dir/"
  cat > "$case_dir/_providers.tf" <<'EOF'
terraform {
  required_providers {
    traceable = { source = "traceableai/traceable" }
  }
}
EOF
  if out="$(cd "$case_dir" && "$TF" validate -no-color 2>&1)"; then
    echo "ok    $name"
  else
    echo "FAIL  $name"
    echo "$out" | grep -v "Provider development overrides" | sed 's/^/      /'
    fail=1
  fi
done
exit $fail
