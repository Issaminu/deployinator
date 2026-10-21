#!/bin/bash
# Install the root-owned parts of Deployinator.
# Usage as root: bash system/install.sh helpers | unit
#   helpers: install the two sudo helper files and the sudoers rule.
#   unit:    install the systemd unit that runs Deployinator as the issam user, then restart it.
set -euo pipefail

dir=$(cd "$(dirname "$0")" && pwd)

case "${1:-}" in
helpers)
	install -o root -g root -m 0755 "$dir/deploy-restart" /usr/local/sbin/deploy-restart
	install -o root -g root -m 0755 "$dir/kvlite-deploy" /usr/local/sbin/kvlite-deploy
	visudo -cf "$dir/deployinator.sudoers"
	install -o root -g root -m 0440 "$dir/deployinator.sudoers" /etc/sudoers.d/deployinator
	visudo -c
	;;
unit)
	install -o root -g root -m 0644 "$dir/deployinator.service" /etc/systemd/system/deployinator.service
	systemctl daemon-reload
	systemctl restart deployinator
	;;
*)
	echo "usage: install.sh helpers | unit" >&2
	exit 2
	;;
esac
