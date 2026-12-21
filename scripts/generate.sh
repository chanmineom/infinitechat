#!/usr/bin/env bash
# Regenerate all goctl artifacts.
#
# goctl refuses to overwrite existing logic/handler files. Delete the target
# file (or the whole logic directory) before regenerating a changed .api.
set -euo pipefail

cd "$(dirname "$0")/.."

echo "== HTTP =="
goctl api go --api service/user/api/user.api --dir service/user/api
goctl api go --api service/offline/api/offline.api --dir service/offline/api
goctl api go --api service/redpacket/api/redpacket.api --dir service/redpacket/api


goctl model mysql ddl -src service/user/model/user/user.sql -dir service/user/model/user/ -style gozero -c
goctl model mysql ddl -src service/user/model/user_balance/user_balance.sql -dir service/user/model/user_balance/ -style gozero -c
goctl model mysql ddl -src service/user/model/balance_log/balance_log.sql -dir service/user/model/balance_log/ -style gozero -c
goctl model mysql ddl -src service/user/model/friend/friend.sql -dir service/user/model/friend/ -style gozero -c
goctl model mysql ddl -src service/user/model/session/session.sql -dir service/user/model/session/ -style gozero -c
goctl model mysql ddl -src service/user/model/user_session/user_session.sql -dir service/user/model/user_session/ -style gozero -c
goctl model mysql ddl -src service/user/model/apply_friend/apply_friend.sql -dir service/user/model/apply_friend/ -style gozero -c

goctl model mysql ddl -src service/offline/model/message/message.sql -dir service/offline/model/message/ -style gozero -c
goctl model mysql ddl -src service/offline/model/system_notification/system_notification.sql -dir service/offline/model/system_notification/ -style gozero -c

goctl model mysql ddl -src service/redpacket/model/red_packet/red_packet.sql -dir service/redpacket/model/red_packet/ -style gozero -c
goctl model mysql ddl -src service/redpacket/model/red_packet_receive/red_packet_receive.sql -dir service/redpacket/model/red_packet_receive/ -style gozero -c

goctl rpc protoc service/user/rpc/user.proto \
  --go_out=service/user/rpc \
  --go-grpc_out=service/user/rpc \
  --zrpc_out=service/user/rpc
