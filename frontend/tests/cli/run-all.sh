#!/usr/bin/env bash
set -euo pipefail

status=0

bash tests/cli/login-success.sh || status=1
bash tests/cli/login-failure.sh || status=1
bash tests/cli/domains-list.sh || status=1
bash tests/cli/purge-hostname.sh || status=1
bash tests/cli/purge-prefix.sh || status=1
bash tests/cli/logs-page.sh || status=1
bash tests/cli/permissions-sidebar.sh || status=1

exit "${status}"
