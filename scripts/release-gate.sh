#!/usr/bin/env bash
# Release gate: runs the end-to-end bot-detection matrix that lives in the PUBLIC test repo
# (kuldeeepy/botsense-xplat, free GitHub Actions) and waits for the result. This private repo cannot
# run Actions itself, so this is how a change here gets tested against the real stack.
#
#   scripts/release-gate.sh [--platforms all|linux|windows|macos] [--kind all|human|bot] [--only a,b] [--pr N]
#
# The tests drive the demo store, and the demo store reports to the collector that is DEPLOYED, so deploy the
# build you want to test first (RUN_E2E=1 ./deploy-collector.sh does both). Needs: gh (logged in), python3.
# Exit 0 only when every scenario passed; any real-shopper failure or harness error exits 1.
set -euo pipefail

REPO="kuldeeepy/botsense-xplat"
WORKFLOW="e2e.yml"
REF="ci"
PLATFORMS="all"; KIND="all"; ONLY=""; PR=""
while [ $# -gt 0 ]; do
  case "$1" in
    --platforms) PLATFORMS="$2"; shift 2;;
    --kind)      KIND="$2"; shift 2;;
    --only)      ONLY="$2"; shift 2;;
    --pr)        PR="$2"; shift 2;;
    *) echo "unknown option: $1" >&2; exit 64;;
  esac
done

command -v gh >/dev/null || { echo "gh is not installed" >&2; exit 69; }
gh auth status >/dev/null 2>&1 || { echo "gh is not logged in (gh auth login)" >&2; exit 69; }

WORK="$(mktemp -d)"; trap 'rm -rf "$WORK"' EXIT
SINCE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "commit under test: $(git rev-parse --short HEAD) ($(git rev-parse --abbrev-ref HEAD))"
echo "dispatching $WORKFLOW on $REPO@$REF (platforms=$PLATFORMS kind=$KIND only='${ONLY:-all}')"
gh workflow run "$WORKFLOW" --repo "$REPO" --ref "$REF" -f platforms="$PLATFORMS" -f kind="$KIND" -f only="$ONLY"

# Find the run we just started (the dispatch call returns no id).
RUN=""
for _ in $(seq 1 30); do
  RUN="$(gh run list --repo "$REPO" --workflow "$WORKFLOW" --event workflow_dispatch --limit 5 \
        --json databaseId,createdAt --jq "[.[] | select(.createdAt >= \"$SINCE\")] | sort_by(.createdAt) | last | .databaseId // empty")"
  [ -n "$RUN" ] && break
  sleep 4
done
[ -n "$RUN" ] || { echo "could not find the dispatched run (is $WORKFLOW on the $REF branch of $REPO?)" >&2; exit 1; }
URL="https://github.com/$REPO/actions/runs/$RUN"
echo "run: $URL"

STATUS=0
gh run watch "$RUN" --repo "$REPO" --exit-status --interval 20 >/dev/null || STATUS=$?

# Per-scenario table from the JSON artifacts each job uploads.
gh run download "$RUN" --repo "$REPO" --dir "$WORK" --pattern 'e2e-results-*' >/dev/null 2>&1 || true
SUMMARY="$WORK/summary.md"
python3 - "$WORK" "$URL" > "$SUMMARY" <<'PY'
import glob, json, sys
work, url = sys.argv[1], sys.argv[2]
rows = []
for f in sorted(glob.glob(f"{work}/**/e2e-results-*.json", recursive=True)):
    job = f.split("e2e-results-")[-1].rsplit(".", 1)[0]
    for r in json.load(open(f)):
        rows.append((job, r.get("name", "?"), r.get("kind", "?"), r.get("expected", ""), r.get("got", "-"),
                     r.get("block_eligible", "-"), str(r.get("status", "")).upper(), "; ".join(r.get("notes", []))[:160]))
bad = [r for r in rows if r[6] in ("FAIL", "HARNESS")]
print(f"### End-to-end matrix: {'FAILED' if bad else 'no failures'} ({len(rows)} scenario runs, {len(bad)} failing)\n{url}\n")
if bad:
    print("| job | scenario | kind | expected | got | block-eligible | result | notes |\n|---|---|---|---|---|---|---|---|")
    for r in bad:
        flag = " **REAL SHOPPER WOULD BE AFFECTED**" if r[2] == "human" and r[6] == "FAIL" else ""
        print("| " + " | ".join(str(x) for x in r[:7]) + f" | {r[7]}{flag} |")
elif not rows:
    print("No result files were found; open the run to see why.")
print(f"\n{sum(1 for r in rows if r[6]=='PASS')} passed, {sum(1 for r in rows if r[6]=='SKIP')} skipped.")
sys.exit(1 if bad or not rows else 0)
PY
PYSTATUS=$?
cat "$SUMMARY"
if [ -n "$PR" ]; then
  gh pr comment "$PR" --repo kuldeeepy/botsense --body-file "$SUMMARY" >/dev/null && echo "result posted to PR #$PR"
fi
[ "$STATUS" -eq 0 ] && [ "$PYSTATUS" -eq 0 ]
