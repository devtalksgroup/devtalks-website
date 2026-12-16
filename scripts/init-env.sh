#!/bin/sh
# Generate a local configuration without overwriting existing credentials.
set -eu
if [ -e .env ] || [ -L .env ]; then
    printf '%s\n' 'Existing .env preserved.'
    exit 0
fi
command -v openssl >/dev/null 2>&1 || {
    printf '%s\n' 'OpenSSL is required for first-time setup. Alternatively copy .env.example to .env and configure it manually.' >&2
    exit 1
}
[ -f .env.example ] || { echo '.env.example not found; run from the project root.' >&2; exit 1; }
umask 077
password=$(openssl rand -hex 24)
secret=$(openssl rand -base64 32)
tmp=$(mktemp .env.tmp.XXXXXXXX)
trap 'rm -f "$tmp"' 0
trap 'exit 1' HUP INT TERM
while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in
        APP_ADMIN_USERNAME=*) printf '%s\n' 'APP_ADMIN_USERNAME=admin' ;;
        APP_ADMIN_PASSWORD=*) printf '%s\n' "APP_ADMIN_PASSWORD=$password" ;;
        APP_SECRET_KEY=*) printf '%s\n' "APP_SECRET_KEY=$secret" ;;
        *) printf '%s\n' "$line" ;;
    esac
done < .env.example > "$tmp"
# Hard-link creation fails rather than overwriting a concurrently created .env.
if ln "$tmp" .env 2>/dev/null; then
    printf '%s\n' 'Created .env (mode 0600).' 'First administrator: admin. Read APP_ADMIN_PASSWORD from .env.' 'Keep APP_SECRET_KEY safe; never commit .env.'
else
    [ -f .env ] || { echo 'Could not create .env.' >&2; exit 1; }
    echo 'Existing .env preserved.'
fi
