#!/bin/sh
# Build the collector on vps-micro-2 and restart the service.
set -e
cd "$(dirname "$0")/collector"
# Override with SSH_KEY=/path/to/key DEPLOY_HOST=user@host when the defaults do not apply.
SSH_KEY="${SSH_KEY:-$HOME/.ssh/oracle-personal}"
DEPLOY_HOST="${DEPLOY_HOST:-ubuntu@100.86.128.97}"
rsync -az --exclude .tmp --exclude "redteam_test.go" -e "ssh -i $SSH_KEY -o IdentitiesOnly=yes" ./ "$DEPLOY_HOST":~/botsense/collector/
ssh -i "$SSH_KEY" -o IdentitiesOnly=yes "$DEPLOY_HOST" 'cd ~/botsense/collector && /usr/local/go/bin/go vet ./... && /usr/local/go/bin/go build -o botsense . && { sudo cp -f /usr/local/bin/botsense /usr/local/bin/botsense.prev 2>/dev/null || true; } && sudo install -m 755 botsense /usr/local/bin/botsense && sudo systemctl restart botsense && sleep 1 && systemctl is-active botsense'

# RUN_E2E=1 ./deploy-collector.sh  -> deploy, then run the end-to-end matrix in the public test repo as a release gate.
# To roll back a bad build: ssh in, `sudo install -m 755 /usr/local/bin/botsense.prev /usr/local/bin/botsense && sudo systemctl restart botsense`.
if [ "${RUN_E2E:-0}" = "1" ]; then
  cd "$(dirname "$0")" && exec scripts/release-gate.sh ${E2E_ARGS:-}
fi
