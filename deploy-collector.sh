#!/bin/sh
# Build the collector on vps-micro-2 and restart the service.
set -e
cd "$(dirname "$0")/collector"
rsync -az -e "ssh -i ~/.ssh/oracle-personal" ./ ubuntu@100.86.128.97:~/botsense/collector/
ssh -i ~/.ssh/oracle-personal ubuntu@100.86.128.97 'cd ~/botsense/collector && /usr/local/go/bin/go vet ./... && /usr/local/go/bin/go build -o botsense . && sudo install -m 755 botsense /usr/local/bin/botsense && sudo systemctl restart botsense && sleep 1 && systemctl is-active botsense'
