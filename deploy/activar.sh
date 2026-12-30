#!/bin/bash
# Activa una versión nueva en el servidor. Vive en
# /usr/local/bin/portfolio-deploy y lo llama GitHub Actions por SSH, como
# usuario `portfolio`, que solo puede ejecutar esto.
#
#   portfolio-deploy api < portfolio-api.gz    (programa en Go)
#   portfolio-deploy web < web.tgz             (carpeta dist/ del frontend)
set -euo pipefail
export PATH=/usr/local/bin:/usr/bin:/bin

API_BIN=/opt/portfolio/bin
API_URL=http://127.0.0.1:3020/api/health
WEB=/var/www/portfolio
KEEP=5

restart_api() {
	sudo -n /usr/bin/systemctl restart portfolio-api
	for _ in $(seq 1 30); do
		curl -fsS -m 2 -o /dev/null "$API_URL" 2>/dev/null && return 0
		sleep 1
	done
	return 1
}

activate_api() {
	local next="$API_BIN/portfolio-api.nueva"
	gunzip -c >"$next"
	chmod 755 "$next"
	if [ -f "$API_BIN/portfolio-api" ]; then
		cp -f "$API_BIN/portfolio-api" "$API_BIN/portfolio-api.anterior"
	fi
	mv -f "$next" "$API_BIN/portfolio-api"

	if restart_api; then
		echo "API activa"
		return
	fi
	echo "La API nueva no responde." >&2
	if [ -f "$API_BIN/portfolio-api.anterior" ]; then
		echo "Vuelvo a la anterior." >&2
		mv -f "$API_BIN/portfolio-api.anterior" "$API_BIN/portfolio-api"
		restart_api || echo "La anterior tampoco responde." >&2
	fi
	exit 1
}

activate_web() {
	local release
	release="$WEB/releases/$(date +%Y%m%d%H%M%S)"
	mkdir -p "$release"
	if ! tar -xzf - -C "$release" || [ ! -f "$release/index.html" ]; then
		rm -rf "$release"
		echo "El paquete no trae index.html: sigue la versión anterior." >&2
		exit 1
	fi
	chmod -R u=rwX,go=rX "$release"
	ln -sfn "$release" "$WEB/current.nueva"
	mv -Tf "$WEB/current.nueva" "$WEB/current"
	echo "Web activa: $(basename "$release")"

	cd "$WEB/releases"
	ls -1 | sort -r | tail -n +$((KEEP + 1)) | xargs -r rm -rf --
}

case "${1:-}" in
api) activate_api ;;
web) activate_web ;;
*)
	echo "Uso: portfolio-deploy api|web" >&2
	exit 2
	;;
esac
