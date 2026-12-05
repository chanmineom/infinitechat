# user model
goctl model mysql ddl -src service/user/model/user/user.sql -dir service/user/model/user/ -style gozero
goctl model mysql ddl -src service/user/model/friend/friend.sql -dir service/user/model/friend/ -style gozero
goctl model mysql ddl -src service/user/model/balance_log/balance_log.sql -dir service/user/model/balance_log/ -style gozero
goctl model mysql ddl -src service/user/model/user_balance/user_balance.sql -dir service/user/model/user_balance/ -style gozero
goctl model mysql ddl -src service/user/model/user_session/user_session.sql -dir service/user/model/user_session/ -style gozero
goctl model mysql ddl -src service/user/model/apply_friend/apply_friend.sql -dir service/user/model/apply_friend/ -style gozero
goctl model mysql ddl -src service/user/model/session/session.sql -dir service/user/model/session/ -style gozero

# user api
goctl api go -api service/user/api/user.api -dir service/user/api/ --style=gozero