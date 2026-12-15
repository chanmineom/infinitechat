package types

import "time"

// MessageBody 承载聊天消息的载荷。
type MessageBody struct {
	Content              string `json:"content,omitempty"`
	ReplyId              *int64 `json:"replyId,omitempty"`
	RedPacketId          string `json:"redPacketId,omitempty"`
	RedPacketWrapperText string `json:"redPacketWrapperText,omitempty"`
}

// MessageRequest 由客户端通过 WebSocket 发送。
type MessageRequest struct {
	SessionId       int64        `json:"sessionId"`
	ReceiverId      *int64       `json:"receiverId,omitempty"`
	SenderId        int64        `json:"senderId"`
	Type            int          `json:"type"`
	SessionType     int          `json:"sessionType"`
	Body            *MessageBody `json:"body"`
	CreatedTime     *time.Time   `json:"createdTime,omitempty"`
	MessageId       int64        `json:"messageId,omitempty"`
	ClientMessageId string       `json:"clientMessageId,omitempty"`
}

// MessageResponse 推送给客户端。
type MessageResponse struct {
	SessionId       int64        `json:"sessionId"`
	SenderId        int64        `json:"senderId"`
	ReceiverId      *int64       `json:"receiverId,omitempty"`
	Type            int          `json:"type"`
	SessionType     int          `json:"sessionType"`
	Body            *MessageBody `json:"body"`
	CreatedTime     string       `json:"createdTime"`
	MessageId       int64        `json:"messageId"`
	ClientMessageId string       `json:"clientMessageId,omitempty"`
	Nickname        string       `json:"nickname,omitempty"`
	Avatar          string       `json:"avatar,omitempty"`
	Role            *int         `json:"role,omitempty"`
}

// MessageErrorResponse 在消息被拒绝时发送。
type MessageErrorResponse struct {
	Type            string `json:"type"`
	ErrorCode       int    `json:"errorCode"`
	ErrorMessage    string `json:"errorMessage"`
	ClientMessageId string `json:"clientMessageId,omitempty"`
	Timestamp       int64  `json:"timestamp"`
}

// 消息类型。
const (
	MessageTypeText      = 0
	MessageTypeImage     = 1
	MessageTypeEmoji     = 2
	MessageTypeRedPacket = 3
)
