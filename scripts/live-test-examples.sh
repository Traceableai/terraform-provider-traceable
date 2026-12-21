#!/usr/bin/env bash
# Live check of every example against a real Traceable tenant:
#   apply -> plan (must show no changes) -> destroy
# Each example's top-level `name` gets a unique suffix so it cannot collide
# with existing rules. Use a NON-PRODUCTION tenant.
#
# Required env: API_TOKEN, PLATFORM_URL (e.g. https://api-dev.traceable.ai)
# Optional env: ONLY="traceable_rate_limiting traceable_data_set"
#               SKIP (default: traceable_waap_config, because apply/destroy
#                     resets all WAF overrides in the tenant)
set -uo pipefail

: "${API_TOKEN:?set API_TOKEN}"
: "${PLATFORM_URL:?set PLATFORM_URL}"
case "$PLATFORM_URL" in
  *api.traceable.ai*) [ "${ALLOW_PROD:-}" = 1 ] || { echo "Refusing to run against production. Set ALLOW_PROD=1 to override."; exit 2; } ;;
esac

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TF="${TF_BIN:-terraform}"
SKIP="${SKIP:-traceable_waap_config}"
RUN_ID="tfdocs-qa-$(date +%s)"
WORK="$(mktemp -d)"
LOGS="${LOGS:-$WORK/logs}"
mkdir -p "$LOGS"

go build -o "$WORK/bin/terraform-provider-traceable" "$ROOT" || exit 1
cat > "$WORK/dev.tfrc" <<EOF
provider_installation {
  dev_overrides {
    "registry.terraform.io/traceableai/traceable" = "$WORK/bin"
  }
  direct {}
}
EOF
export TF_CLI_CONFIG_FILE="$WORK/dev.tfrc" TF_IN_AUTOMATION=1

results=()
for dir in "$ROOT"/examples/resources/*/; do
  name="$(basename "$dir")"
  [ -f "$dir/resource.tf" ] || continue
  if [ -n "${ONLY:-}" ] && [[ " $ONLY " != *" $name "* ]]; then continue; fi
  if [[ " $SKIP " == *" $name "* ]]; then results+=("SKIP  $name"); continue; fi

  case_dir="$WORK/cases/$name"; mkdir -p "$case_dir"
  # Make the first top-level name unique for this run.
  awk -v sfx="$RUN_ID" '!done && /^[[:space:]]*name[[:space:]]*=[[:space:]]*"/ {sub(/"[[:space:]]*$/, "-" sfx "\""); done=1} {print}' \
    "$dir/resource.tf" > "$case_dir/resource.tf"
  printf 'terraform {\n  required_providers {\n    traceable = { source = "traceableai/traceable" }\n  }\n}\n' > "$case_dir/_providers.tf"

  log="$LOGS/$name.log"
  status="ok"
  ( cd "$case_dir"
    "$TF" apply -auto-approve -no-color >"$log" 2>&1 || exit 11
    "$TF" plan -detailed-exitcode -no-color >>"$log" 2>&1; rc=$?
    [ $rc -eq 0 ] || exit $((rc == 2 ? 12 : 13))
  ); rc=$?
  case $rc in
    0) ;; 11) status="FAIL-apply";; 12) status="DRIFT (plan not empty after apply)";; *) status="FAIL-plan";;
  esac
  # Always try to clean up, even after a failure.
  ( cd "$case_dir" && "$TF" destroy -auto-approve -no-color >>"$log" 2>&1 ) || status="$status + FAIL-destroy (clean up by hand!)"
  results+=("$(printf '%-6s %s  (log: %s)' "${status%% *}" "$name" "$log")")
  if [ "$status" != ok ]; then echo "--- $name: $status"; grep -A8 "Error:" "$log" | head -24; fi
done

echo; echo "Run id: $RUN_ID"; printf '%s\n' "${results[@]}"
printf '%s\n' "${results[@]}" | grep -qvE '^(ok|SKIP)' && exit 1 || exit 0
