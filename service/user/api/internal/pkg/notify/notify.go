// notify 包将系统通知推送到 Kafka。实时服务消费这些通知并转发到 WebSocket 客户端。
package notify

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/common/kafka"
	userconst "github.com/chanmineom/infinitechat/service/user/api/internal/pkg/constants"
)

// Message 是系统通知的载荷.
type Message struct {
	MessageId   string         `json:"messageId"`
	SessionId   *int64         `json:"sessionId"`
	SenderId    *int64         `json:"senderId"`
	ReceiverId  int64          `json:"receiverId"`
	Type        int            `json:"type"`
	SessionType *int           `json:"sessionType"`
	Timestamp   int64          `json:"timestamp"`
	Body        map[string]any `json:"body"`
}

// Notifier 发布通知。
type Notifier struct {
	pusher *kafka.PusherManager
}

// New 返回一个 Notifier；pusher 为 nil 时禁用发布。
func New(pusher *kafka.PusherManager) *Notifier {
	return &Notifier{
		pusher: pusher,
	}
}

func (n *Notifier) push(ctx context.Context, m Message) {
	if n == nil || n.pusher == nil {
		return
	}
	if err := n.pusher.KPush(ctx, constants.KafkaTopicSystemNotify, strconv.FormatInt(m.ReceiverId, 10), m); err != nil {
		// 通知是尽力而为的，调用方已完成提交。
		_ = err
	}
}

// NewSession 通知用户已创建一个新会话。
func (n *Notifier) NewSession(senderID, receiverID, sessionID int64, sessionType int, sessionName, avatar string) {
	sessionTypeCopy := sessionType
	n.push(context.Background(), Message{
		MessageId:   newMessageID(),
		SessionId:   &sessionID,
		SenderId:    &senderID,
		ReceiverId:  receiverID,
		Type:        userconst.TypeSystemNewSession,
		SessionType: &sessionTypeCopy,
		Timestamp:   time.Now().UnixMilli(),
		Body: map[string]any{
			"sessionName": sessionName,
			"avatar":      avatar,
		},
	})
}

// NewApply 通知用户有人发送了好友申请。
func (n *Notifier) NewApply(receiverID, applyUserID int64, nickname, avatar, msg string) {
	n.push(context.Background(), Message{
		MessageId:  newMessageID(),
		SenderId:   &applyUserID,
		ReceiverId: receiverID,
		Type:       userconst.TypeSystemNewApply,
		Timestamp:  time.Now().UnixMilli(),
		Body: map[string]any{
			"nickname": nickname,
			"avatar":   avatar,
			"msg":      msg,
		},
	})
}

// GroupNewSession 通知成员他们加入了一个群会话。
func (n *Notifier) GroupNewSession(receiverID, sessionID int64, sessionName, avatar string, creatorID int64, members int) {
	sessionType := userconst.SessionTypeGroup
	n.push(context.Background(), Message{
		MessageId:   newMessageID(),
		SessionId:   &sessionID,
		ReceiverId:  receiverID,
		Type:        userconst.TypeSystemNewGroupSession,
		SessionType: &sessionType,
		Timestamp:   time.Now().UnixMilli(),
		Body: map[string]any{
			"sessionName":  sessionName,
			"avatar":       avatar,
			"creatorId":    creatorID,
			"membersCount": members,
		},
	})
}

// GroupKick 通知成员他们被移出了群组。
func (n *Notifier) GroupKick(receiverID, sessionID int64, operatorID int64, memberIDs []int64) {
	sessionType := userconst.SessionTypeGroup
	n.push(context.Background(), Message{
		MessageId:   newMessageID(),
		SessionId:   &sessionID,
		ReceiverId:  receiverID,
		Type:        userconst.TypeSystemGroupKick,
		SessionType: &sessionType,
		Timestamp:   time.Now().UnixMilli(),
		Body: map[string]any{
			"memberIds":  memberIDs,
			"operatorId": operatorID,
		},
	})
}

func newMessageID() string {
	return fmt.Sprintf("msg_%d_%d", time.Now().UnixMilli(), idgen.Next())
}
