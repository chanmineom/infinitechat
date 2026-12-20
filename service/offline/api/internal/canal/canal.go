package canal

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/common/types"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/config"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/rpc/userrpc"
	"github.com/withlin/canal-go/client"
	pbe "github.com/withlin/canal-go/protocol/entry"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/protobuf/proto"
)

const (
	batchSize    = 1000
	idleInterval = 5 * time.Second
	messageTable = "message"
)

// Runner 消费 message 表的 binlog，并更新 Redis 离线缓存。
type Runner struct {
	cfg config.CanalConf
	svc *svc.ServiceContext
}

// New 创建一个 Canal runner。
func New(cfg config.CanalConf, svcCtx *svc.ServiceContext) *Runner {
	return &Runner{
		cfg: cfg,
		svc: svcCtx,
	}
}

// Start 会阻塞，直到 ctx 被取消或 Canal 连接失败。
func (r *Runner) Start(ctx context.Context) {
	connector := client.NewSimpleCanalConnector(
		r.cfg.Host, r.cfg.Port,
		r.cfg.Username, r.cfg.Password,
		r.cfg.Destination, 60000, 0,
	)

	if err := connector.Connect(); err != nil {
		logx.Errorf("offline: canal connect failed: %v", err)
		return
	}
	defer connector.DisConnection()

	if err := connector.Subscribe(r.cfg.Filter); err != nil {
		logx.Errorf("offline: canal subscribe failed: %v", err)
		return
	}
	logx.Infof("offline: canal connected, destination=%s schema=%s", r.cfg.Destination, r.cfg.Schema)

	for {
		select {
		case <-ctx.Done():
			logx.Info("offline: canal runner stopped")
			return
		default:
		}

		msg, err := connector.Get(batchSize, nil, nil)
		if err != nil {
			logx.Errorf("offline: canal get failed: %v", err)
			time.Sleep(idleInterval)
			continue
		}
		if msg.Id == -1 || len(msg.Entries) == 0 {
			time.Sleep(idleInterval)
			continue
		}
		r.handleEntries(ctx, msg.Entries)
	}
}

func (r *Runner) handleEntries(ctx context.Context, entries []pbe.Entry) {
	for i := range entries {
		entry := &entries[i]
		if entry.GetEntryType() == pbe.EntryType_TRANSACTIONBEGIN ||
			entry.GetEntryType() == pbe.EntryType_TRANSACTIONEND {
			continue
		}

		rowChange := &pbe.RowChange{}
		if err := proto.Unmarshal(entry.GetStoreValue(), rowChange); err != nil {
			logx.WithContext(ctx).Errorf("offline: parse binlog event: %v", err)
			continue
		}

		header := entry.GetHeader()
		if header == nil {
			continue
		}
		if header.GetTableName() != messageTable {
			continue
		}
		if r.cfg.Schema != "" && header.GetSchemaName() != r.cfg.Schema {
			continue
		}
		if rowChange.GetEventType() != pbe.EventType_INSERT {
			continue
		}

		for _, row := range rowChange.GetRowDatas() {
			r.handleInsert(ctx, row.GetAfterColumns())
		}
	}
}

func (r *Runner) handleInsert(ctx context.Context, columns []*pbe.Column) {
	colMap := make(map[string]string, len(columns))
	for _, col := range columns {
		colMap[col.GetName()] = col.GetValue()
	}

	msg := messageFromColumns(colMap)
	r.cacheMessage(ctx, msg)
}

type cachedMessage struct {
	SessionId   int64              `json:"sessionId"`
	SenderId    int64              `json:"senderId"`
	MessageId   int64              `json:"messageId"`
	Type        int                `json:"type"`
	SessionType int                `json:"sessionType"`
	CreatedTime string             `json:"createdTime"`
	Body        *types.MessageBody `json:"body"`
	Name        string             `json:"name"`
	Avatar      string             `json:"avatar"`
}

func messageFromColumns(cols map[string]string) *cachedMessage {
	msg := &cachedMessage{}
	msg.SessionId, _ = strconv.ParseInt(cols["session_id"], 10, 64)
	msg.SenderId, _ = strconv.ParseInt(cols["sender_id"], 10, 64)
	msg.MessageId, _ = strconv.ParseInt(cols["message_id"], 10, 64)
	msg.Type, _ = strconv.Atoi(cols["type"])
	msg.SessionType, _ = strconv.Atoi(cols["session_type"])
	msg.CreatedTime = cols["created_time"]

	if msg.Type == types.MessageTypeRedPacket {
		body := &types.MessageBody{}
		_ = json.Unmarshal([]byte(cols["content"]), body)
		msg.Body = body
	} else {
		body := &types.MessageBody{Content: cols["content"]}
		if v := cols["reply_id"]; v != "" {
			if replyID, err := strconv.ParseInt(v, 10, 64); err == nil {
				body.ReplyId = &replyID
			}
		}
		msg.Body = body
	}
	return msg
}

// cacheMessage 写入会话 zset、活跃会话 zset，以及离线的按用户快照和未读数计数器。
func (r *Runner) cacheMessage(ctx context.Context, msg *cachedMessage) {
	sessionKey := fmt.Sprintf("session:%d", msg.SessionId)

	var receivers []int64
	if err := r.svc.DB.QueryRowsCtx(ctx, &receivers,
		"SELECT user_id FROM user_session WHERE session_id = ?", msg.SessionId,
	); err != nil || len(receivers) == 0 {
		return
	}

	users := r.userInfos(ctx, receivers)
	if info, ok := users[msg.SenderId]; ok {
		msg.Name = info.Nickname
		msg.Avatar = info.Avatar
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	created, err := time.ParseInLocation("2006-01-02 15:04:05", msg.CreatedTime, loc)
	if err != nil {
		logx.WithContext(ctx).Errorf("offline: parse message time %q: %v", msg.CreatedTime, err)
		return
	}
	score := created.UnixMilli()

	// 1. session zset + drop entries older than 7 days
	_, _ = r.svc.Redis.Zadd(sessionKey, score, string(payload))
	_, _ = r.svc.Redis.Zremrangebyscore(sessionKey, 0, time.Now().UnixMilli()-constants.SevenDaysMillis)

	// 2. active sessions
	_, _ = r.svc.Redis.Zadd("session:active", score, strconv.FormatInt(msg.SessionId, 10))

	// 3. offline snapshots and unread counters
	for _, receiverID := range receivers {
		if receiverID == msg.SenderId {
			continue
		}
		online, _ := r.svc.Redis.Hexists(constants.RedisWsServerUri, strconv.FormatInt(receiverID, 10))
		if online {
			continue
		}

		lastContent := ""
		if msg.Body != nil {
			if msg.Type == types.MessageTypeRedPacket {
				lastContent = "[红包] " + msg.Body.RedPacketWrapperText
			} else {
				lastContent = msg.Body.Content
			}
		}

		fields, _ := json.Marshal(map[string]string{
			"type":           strconv.Itoa(msg.Type),
			"sessionType":    strconv.Itoa(msg.SessionType),
			"senderId":       strconv.FormatInt(msg.SenderId, 10),
			"avatar":         msg.Avatar,
			"name":           msg.Name,
			"lastMsgContent": lastContent,
			"lastMsgTime":    msg.CreatedTime,
		})

		_ = r.svc.Redis.Hset(fmt.Sprintf("user:%d", receiverID), strconv.FormatInt(msg.SessionId, 10), string(fields))
		_, _ = r.svc.Redis.Hincrby(fmt.Sprintf("user:%d:count", receiverID), strconv.FormatInt(msg.SessionId, 10), 1)
	}
}

func (r *Runner) userInfos(ctx context.Context, ids []int64) map[int64]*userrpc.UserInfoItem {
	result := make(map[int64]*userrpc.UserInfoItem, len(ids))
	resp, err := r.svc.UserRpc.BatchGetUserInfos(ctx, &userrpc.BatchGetUserInfosReq{
		UserIds: ids,
	})
	if err != nil || resp == nil {
		return result
	}
	for _, item := range resp.GetUsers() {
		result[item.UserId] = item
	}
	return result
}
