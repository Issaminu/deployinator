#!/bin/bash
# Deployinator runs this script as the issam user for each push event of Issaminu/kvlite.
# The work needs root, so it lives in a root-owned file that sudo allows without a password.
# The source of that file is system/kvlite-deploy, and system/install.sh installs it.
set -euo pipefail

exec sudo -n /usr/local/sbin/kvlite-deploy
