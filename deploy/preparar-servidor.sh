#!/bin/bash
# Prepara el servidor una sola vez. Se puede repetir sin romper nada.
#
#   sudo bash preparar-servidor.sh clave-api.pub clave-web.pub
#
# Necesita PostgreSQL, Caddy y systemd ya instalados. En la misma carpeta
# tienen que estar activar.sh, portfolio-api.service y Caddyfile.
set -euo pipefail
cd "$(dirname "$0")"

API_KEY=${1:?Falta la clave pública del deploy de la API}
WEB_KEY=${2:?Falta la clave pública del deploy de la web}
ENV_FILE=/etc/portfolio.env
CADDYFILE=/etc/caddy/Caddyfile
[ "$(id -u)" = 0 ] || { echo "Correr con sudo" >&2; exit 1; }

echo "1. Usuario y carpetas"
id portfolio &>/dev/null || useradd --system --user-group \
	--home-dir /opt/portfolio --no-create-home --shell /bin/bash portfolio
install -d -o root -g root -m 755 /opt/portfolio
install -d -o portfolio -g portfolio -m 755 /opt/portfolio/bin \
	/var/www/portfolio /var/www/portfolio/releases
install -d -o root -g portfolio -m 750 /opt/portfolio/cv
install -o root -g root -m 755 activar.sh /usr/local/bin/portfolio-deploy
command -v restorecon >/dev/null && restorecon -R /opt/portfolio /var/www/portfolio

echo "2. Base de datos"
# Se entra por el socket local con el usuario del sistema: no hay contraseña.
as_postgres() { (cd / && sudo -u postgres psql -v ON_ERROR_STOP=1 -tAc "$1"); }
[ "$(as_postgres "SELECT 1 FROM pg_roles WHERE rolname='portfolio'")" ] ||
	as_postgres "CREATE ROLE portfolio LOGIN CONNECTION LIMIT 15"
[ "$(as_postgres "SELECT 1 FROM pg_database WHERE datname='portfolio'")" ] ||
	as_postgres "CREATE DATABASE portfolio OWNER portfolio"
as_postgres "REVOKE CONNECT ON DATABASE portfolio FROM PUBLIC"
(cd / && sudo -u portfolio psql -h /var/run/postgresql -tAc "SELECT 'base lista'")

echo "3. Configuración privada"
if [ ! -f "$ENV_FILE" ]; then
	install -o root -g root -m 600 /dev/null "$ENV_FILE"
	cat >"$ENV_FILE" <<-'ENV'
		LISTEN_ADDR=127.0.0.1:3020
		DATABASE_URL=postgres:///portfolio?host=/var/run/postgresql
		TRUST_PROXY=true
		CV_DIR=/opt/portfolio/cv
		MAIL_TO=
		MAIL_FROM=
		RESEND_API_KEY=
	ENV
fi

echo "4. Servicio"
install -o root -g root -m 644 portfolio-api.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable portfolio-api

echo "5. Acceso del deploy: cada clave solo puede activar lo suyo"
install -d -o root -g root -m 755 /etc/ssh/authorized_keys
{
	printf 'command="/usr/local/bin/portfolio-deploy api",restrict %s\n' \
		"$(tr -d '\r' <"$API_KEY")"
	printf 'command="/usr/local/bin/portfolio-deploy web",restrict %s\n' \
		"$(tr -d '\r' <"$WEB_KEY")"
} >/etc/ssh/authorized_keys/portfolio
chmod 644 /etc/ssh/authorized_keys/portfolio
command -v restorecon >/dev/null && restorecon -R /etc/ssh/authorized_keys
cat >/etc/ssh/sshd_config.d/50-portfolio-deploy.conf <<-'SSH'
	Match User portfolio
	    AuthorizedKeysFile /etc/ssh/authorized_keys/%u
	Match all
SSH
if ! sshd -t; then
	rm -f /etc/ssh/sshd_config.d/50-portfolio-deploy.conf
	echo "sshd rechazó la configuración: no cambié nada." >&2
	exit 1
fi
systemctl reload sshd
echo 'portfolio ALL=(root) NOPASSWD: /usr/bin/systemctl restart portfolio-api' \
	>/etc/sudoers.d/portfolio-deploy
chmod 440 /etc/sudoers.d/portfolio-deploy
visudo -cqf /etc/sudoers.d/portfolio-deploy || {
	rm -f /etc/sudoers.d/portfolio-deploy
	exit 1
}

echo "6. Caddy"
if ! grep -qE '^juancruzdillon\.com\.ar' "$CADDYFILE"; then
	backup="$CADDYFILE.bak-portfolio-$(date +%Y%m%d%H%M%S)"
	cp -p "$CADDYFILE" "$backup"
	{
		echo
		cat Caddyfile
	} >>"$CADDYFILE"
	if ! caddy validate --config "$CADDYFILE" --adapter caddyfile; then
		cp -p "$backup" "$CADDYFILE"
		echo "Caddy rechazó la configuración: dejé la anterior." >&2
		exit 1
	fi
	systemctl reload caddy
fi
echo "Servidor listo"
