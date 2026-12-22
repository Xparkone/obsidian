#!/bin/sh
set -eu
: "${MYSQL_DSN:?请先配置 MYSQL_DSN 指向独立的 MySQL 数据库}"
cd "$(dirname "$0")"
work=$(mktemp -d)
echo "临时构建目录 $work"
mkdir "$work/web"
cp *.go go.mod go.sum *.sql "$work/"
cp web/*.ts web/*.vue web/*.json web/*.html web/*.mjs "$work/web/"
cd "$work"
(cd web && npm ci --no-fund --no-audit && npm run build)
go build -o console .
echo "本机控制台 http://127.0.0.1:18763"
exec ./console
