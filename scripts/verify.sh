#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
compose() { docker compose --env-file out/runtime/compose.env "$@"; }
id=$(go run -mod=readonly ./cmd/smoke "$(compose port course 10080)")
for attempt in $(seq 1 30); do
  event=$(compose logs --no-color collector | grep -F "$id" | grep 'Body: Str' | grep -F '"action":"course.course.update"' | grep -F '"tenantID":"school-a"' | grep -F '"path":"/title"' | head -1)
  if [ -n "$event" ]; then
    case "$event" in *demo-private-teaching-notes*|*teachingNotes*) echo '审计正文包含教师备课备注' >&2; exit 1;; esac
    echo "课程 $id 已创建、读回并更新。缺租户写入与跨租户读取均被拒绝，Collector 已收到排除备课备注的事件。"
    exit 0
  fi
  sleep 1
done
echo "未收到课程 $id 的审计事件" >&2
exit 1
