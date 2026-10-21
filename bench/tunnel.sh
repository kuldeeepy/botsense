#!/bin/sh
# Debug views live on the collector's internal port; reach them through SSH.
pgrep -f "18444:127.0.0.1:8444" >/dev/null || ssh -i ~/.ssh/oracle-personal -f -N -L 18444:127.0.0.1:8444 ubuntu@100.86.128.97
