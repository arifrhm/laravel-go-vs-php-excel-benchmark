#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DB_PORT="${DB_PORT:-3307}"
export DATABASE_URL="mysql://root@127.0.0.1:${DB_PORT}/benchmark"

echo "==> 1. Starting MySQL 8.4 container (port ${DB_PORT})..."
if ! docker ps --format '{{.Names}}' | grep -q '^bench-mysql$'; then
  docker rm -f bench-mysql >/dev/null 2>&1 || true
  docker run -d --name bench-mysql \
    -e MYSQL_ALLOW_EMPTY_PASSWORD=yes \
    -e MYSQL_DATABASE=benchmark \
    -p "${DB_PORT}:3306" \
    mysql:8.4 --innodb-buffer-pool-size=1G --max-allowed-packet=64M
fi

for _ in {1..30}; do
  if docker exec bench-mysql mysqladmin ping -h 127.0.0.1 --silent >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

echo "==> 2. Generating 1,000,000-row Excel file..."
if [ ! -f "${ROOT_DIR}/data_1m.xlsx" ]; then
  (cd "${ROOT_DIR}/gen_xlsx" && go run .)
fi

echo "==> 3. Building & migrating Laravel for Go..."
(cd "${ROOT_DIR}/app-go" && go build -trimpath -ldflags="-s -w" -o app . && ./app migrate)

echo "==> 4. Installing PHP dependencies..."
if [ ! -d "${ROOT_DIR}/app-php/vendor" ]; then
  (cd "${ROOT_DIR}/app-php" && composer install --no-interaction --quiet)
fi

echo "==> 5. Running 1M Excel import (Laravel for Go)..."
(cd "${ROOT_DIR}/app-go" && /usr/bin/time -l ./app import:excel)
docker exec bench-mysql mysql -u root benchmark -e "SELECT COUNT(*) AS go_rows FROM employees;"

echo "==> 6. Running 1M Excel import (Laravel for PHP + OpenSpout)..."
(cd "${ROOT_DIR}/app-php" && /usr/bin/time -l env DB_CONNECTION=mysql DB_HOST=127.0.0.1 DB_PORT="${DB_PORT}" DB_DATABASE=benchmark DB_USERNAME=root DB_PASSWORD="" php artisan import:excel)
docker exec bench-mysql mysql -u root benchmark -e "SELECT COUNT(*) AS php_rows FROM employees;"

echo "==> 7. Running HTTP benchmark (Laravel for Go on :18081)..."
(
  cd "${ROOT_DIR}/app-go"
  APP_ENV=production APP_DEBUG=false APP_URL="http://127.0.0.1:18081" LOG_LEVEL=error ./app serve --host 127.0.0.1 --port 18081 >/tmp/app-go-serve.log 2>&1 &
  GO_PID=$!
  trap "kill $GO_PID 2>/dev/null || true" EXIT
  for _ in {1..30}; do curl -sf http://127.0.0.1:18081/api/version >/dev/null && break; sleep 0.2; done
  oha -z 10s -c 64 --no-tui http://127.0.0.1:18081/api/version
  echo "GO_RSS_KB: $(ps -o rss= -p $GO_PID | tr -d ' ')"
)

echo "==> 8. Running HTTP benchmark (Laravel for PHP + Octane FrankenPHP on :18082)..."
(
  cd "${ROOT_DIR}/app-php"
  APP_ENV=production APP_DEBUG=false DB_CONNECTION=mysql DB_HOST=127.0.0.1 DB_PORT="${DB_PORT}" DB_DATABASE=benchmark DB_USERNAME=root DB_PASSWORD="" php artisan route:cache >/dev/null
  APP_ENV=production APP_DEBUG=false DB_CONNECTION=mysql DB_HOST=127.0.0.1 DB_PORT="${DB_PORT}" DB_DATABASE=benchmark DB_USERNAME=root DB_PASSWORD="" php artisan octane:frankenphp --host=127.0.0.1 --port=18082 --admin-port=2029 --workers=4 >/tmp/app-php-octane.log 2>&1 &
  PHP_PID=$!
  trap "kill $PHP_PID 2>/dev/null || true" EXIT
  for _ in {1..40}; do curl -sf http://127.0.0.1:18082/api/version >/dev/null && break; sleep 0.25; done
  oha -z 10s -c 64 --no-tui http://127.0.0.1:18082/api/version
  ps -eo pid,rss,comm | grep -E "frankenphp" | grep -v grep || true
)
