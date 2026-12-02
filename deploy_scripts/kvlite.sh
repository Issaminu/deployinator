#!/bin/bash
# Deployinator runs this script as the deployinator user for each push event of Issaminu/kvlite.
# The work needs root, so this script only writes a trigger file.
# The root-owned kvlite-deploy.path unit sees the change and starts kvlite-deploy.service, which runs /usr/local/sbin/kvlite-deploy.
# The source of that file is system/kvlite-deploy, and system/install.sh installs it.
set -euo pipefail

date +%s.%N >/var/lib/deployinator/triggers/kvlite-deploy
echo "kvlite: started the deploy steps; see journalctl -u kvlite-deploy"
