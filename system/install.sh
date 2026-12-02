#!/bin/bash
# Install the root-owned parts of Deployinator.
# Usage as root: bash system/install.sh user | helpers | unit
#   user:    create the deployinator system user and its trigger directory, and give it the Deployinator directory.
#   helpers: install the root path units that restart the allowed services, and the kvlite deploy steps.
#   unit:    install the systemd unit that runs Deployinator as the deployinator user, then restart it.
set -euo pipefail

dir=$(cd "$(dirname "$0")" && pwd)
repo=$(dirname "$dir")

# The services that a deploy script can restart with system/request-restart.
restart_allow_list="deployinator donut php-fpm mysqld"

case "${1:-}" in
user)
	if ! id deployinator >/dev/null 2>&1; then
		useradd --system --create-home --home-dir /var/lib/deployinator --shell /sbin/nologin deployinator
	fi
	install -d -o deployinator -g deployinator -m 0755 /var/lib/deployinator/triggers
	chown -R deployinator:deployinator "$repo"
	# The .env file holds SECRET_KEY, so only the deployinator user can read it.
	if [ -f "$repo/.env" ]; then
		chmod 0600 "$repo/.env"
	fi
	;;
helpers)
	install -o root -g root -m 0755 "$dir/kvlite-deploy" /usr/local/sbin/kvlite-deploy
	for unit in deploy-restart@.path deploy-restart@.service kvlite-deploy.path kvlite-deploy.service; do
		install -o root -g root -m 0644 "$dir/$unit" "/etc/systemd/system/$unit"
	done
	systemctl daemon-reload
	for service in $restart_allow_list; do
		systemctl enable --now "deploy-restart@$service.path"
	done
	systemctl enable --now kvlite-deploy.path
	# Older versions used sudo. Remove those files, so the deployinator user has no sudo rights.
	rm -f /etc/sudoers.d/deployinator /usr/local/sbin/deploy-restart
	;;
unit)
	install -o root -g root -m 0644 "$dir/deployinator.service" /etc/systemd/system/deployinator.service
	systemctl daemon-reload
	systemctl restart deployinator
	;;
*)
	echo "usage: install.sh user | helpers | unit" >&2
	exit 2
	;;
esac
