#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p out/image
arch=$(docker version --format '{{.Server.Arch}}')
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -mod=readonly -trimpath -ldflags='-s -w' -o out/image/course ./backend/edu/course/cmd/app
if [ ! -d out/runtime ]; then
  # 凭据与 MySQL 卷共用生命周期，完整生成后才启用这套配置。
  tmp=$(mktemp -d "$PWD/out/.runtime.XXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  (
    cd "$tmp"
    mkdir audit audit-certs collector course
    db=$(openssl rand -hex 16)
    audit_db=$(openssl rand -hex 16)
    printf 'DEMO_DB_PASSWORD=%s\n' "$db" > compose.env
    printf "CREATE DATABASE audit; CREATE USER 'audit'@'%%' IDENTIFIED BY '%s'; GRANT ALL ON audit.* TO 'audit'@'%%';\n" "$audit_db" > init.sql
    openssl req -x509 -newkey rsa:2048 -nodes -days 365 -subj /CN=edu-demo-ca -keyout ca.key -out ca.crt 2>/dev/null
    for role in collector audit-certs; do
      openssl req -new -newkey rsa:2048 -nodes -subj "/CN=$role" -keyout "$role/tls.key" -out request.csr 2>/dev/null
      printf 'subjectAltName=DNS:%s\nextendedKeyUsage=serverAuth,clientAuth\n' "$role" > extensions
      openssl x509 -req -in request.csr -CA ca.crt -CAkey ca.key -CAcreateserial -days 365 -extfile extensions -out "$role/tls.crt" 2>/dev/null
      cp ca.crt "$role/"
      chmod 444 "$role/tls.key"
    done
    rm ca.key ca.crt ca.srl request.csr extensions
    cat >audit/config.yaml <<YAML
server: {name: base-audit, scope: platform, grpc: {addr: "0.0.0.0:10012", timeout: 10s}}
data:
  secret: "$(openssl rand -hex 16)"
  database: {driver: mysql, source: "audit:$audit_db@tcp(mysql:3306)/audit?parseTime=true"}
  redis: {isSingle: true, addr: "redis:6379"}
extra:
  producer: {project: edu-demo}
  audit:
    defaultDestination: local
    destinations:
      local: {endpoint: "collector:4317", timeoutSeconds: 5, caFile: /certs/ca.crt, serverName: collector, certFile: /certs/tls.crt, keyFile: /certs/tls.key}
YAML
    cat >course/config.yaml <<YAML
server: {name: edu-course, env: local, grpc: {addr: "0.0.0.0:10080", timeout: 10s}}
manageAuth: {type: iam, addr: "base-iam:10006"}
data:
  secret: "$(openssl rand -hex 16)"
  database: {driver: mysql, source: "course:$db@tcp(mysql:3306)/course?parseTime=true"}
  redis: {isSingle: true, addr: "redis:6379"}
services: {base-audit: "base-audit:10012"}
YAML
    chmod 755 course audit audit-certs collector
    chmod 444 course/config.yaml audit/config.yaml init.sql collector/*.crt audit-certs/*.crt
  )
  mv "$tmp" out/runtime
fi
docker compose --env-file out/runtime/compose.env up -d --build --wait
