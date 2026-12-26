// Package websocket 实现实时 WebSocket 端点。
package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/common/idgen"
	"github.com/chanmineom/infinitechat/common/types"
	"github.com/chanmineom/infinitechat/service/realtime/internal/channelmgr"
	rtc "github.com/chanmineom/infinitechat/service/realtime/internal/constants"
	"github.com/chanmineom/infinitechat/service/realtime/internal/svc"
	"github.com/chanmineom/infinitechat/service/user/rpc/userrpc"
	"github.com/gorilla/websocket"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	readTimeout    = 60 * time.Second
	writeTimeout   = 10 * time.Second
	maxMessageSize = 65535
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Start 在配置的端口上启动 WebSocket 服务并阻塞运行。
func Start(c *svc.ServiceContext) {
	path := c.Config.WebSocket.Path
	if path == "" {
		path = constants.WsServiceUri
	}

	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		handle(w, r, c)
	})

	addr := fmt.Sprintf(":%d", c.Config.WebSocket.Port)
	logx.Infof("realtime: websocket listening on %s%s", addr, path)
	if err := http.ListenAndServe(addr, mux); err != nil {
		logx.Errorf("realtime: websocket server stopped: %v", err)
	}
}

func handle(w http.ResponseWriter, r *http.Request, c *svc.ServiceContext) {
	userID := r.Header.Get("UserId")
	if userID == "" {
		userID = r.URL.Query().Get("UserId")
	}
	if userID == "" {
		userID = r.URL.Query().Get("userId")
	}
	if userID == "" {
		http.Error(w, "缺少 UserId", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logx.Errorf("realtime: upgrade failed, userId=%s: %v", userID, err)
		return
	}

	client := c.ChannelManager.Add(userID, conn)
	wsAddr := fmt.Sprintf("%s:%d", c.Config.Etcd.PublicIP, c.Config.WebSocket.Port)
	if err := c.Redis.HsetCtx(r.Context(), constants.RedisWsServerUri, userID, wsAddr); err != nil {
		logx.Errorf("realtime: cache online state, userId=%s: %v", userID, err)
	}
	defer clear(conn, c)

	conn.SetReadLimit(maxMessageSize)
	_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(readTimeout))
	})

	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				logx.Errorf("realtime: unexpected close, userId=%s: %v", userID, err)
			}
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(readTimeout))

		if string(payload) == rtc.HeartbeatPing {
			if err := client.Write([]byte(rtc.HeartbeatPong)); err != nil {
				logx.Errorf("realtime: write pong, userId=%s: %v", userID, err)
				return
			}
			continue
		}

		handleMessage(client, payload, c)
	}
}

func handleMessage(client *channelmgr.Client, payload []byte, c *svc.ServiceContext) {
	var req types.MessageRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		sendError(client, "", rtc.ErrorCodeParamsError, "消息格式错误")
		return
	}

	req.MessageId = idgen.Next()
	now := time.Now()
	req.CreatedTime = &now

	if code, msg := check(req.SessionType, req.ReceiverId); code != 0 {
		sendError(client, req.ClientMessageId, code, msg)
		return
	}

	if result := validate(c, &req); result != nil && !result.allowed {
		msg := rtc.ValidationErrorMessages[int(result.code)]
		if msg == "" {
			msg = result.reason
		}
		sendError(client, req.ClientMessageId, int(result.code), msg)
		return
	}

	encoded, err := json.Marshal(req)
	if err != nil {
		sendError(client, req.ClientMessageId, rtc.ErrorCodeParamsError, "系统错误，请稍后重试")
		return
	}

	if c.StorePusher != nil {
		if err := c.StorePusher.Push(context.Background(), string(encoded)); err != nil {
			logx.Errorf("realtime: push store topic, messageId=%d: %v", req.MessageId, err)
		}
	}
	if c.MessagePusher != nil {
		key := strconv.FormatInt(req.SessionId, 10)
		if err := c.MessagePusher.KPush(context.Background(), key, string(encoded)); err != nil {
			logx.Errorf("realtime: push message topic, messageId=%d: %v", req.MessageId, err)
		}
	}
}

func check(sessionType int, receiverID *int64) (int, string) {
	if sessionType == rtc.SessionTypeSingle && receiverID == nil {
		return rtc.ErrorCodeSingleType, "单聊消息必须指定接收者"
	}
	if sessionType == rtc.SessionTypeGroup && receiverID != nil {
		return rtc.ErrorCodeGroupType, "群聊消息不需要指定接收者"
	}
	return 0, ""
}

type validationResult struct {
	allowed bool
	reason  string
	code    int32
}

// validate 通过 user RPC 校验发送权限。RPC 调用失败时拒绝该消息（fail closed）。
func validate(c *svc.ServiceContext, req *types.MessageRequest) *validationResult {
	if c.UserRpc == nil {
		return &validationResult{
			allowed: false,
			reason:  "SERVICE_UNAVAILABLE",
			code:    rtc.ErrorCodeServiceUnavail,
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	switch req.SessionType {
	case rtc.SessionTypeSingle:
		if req.ReceiverId == nil {
			return nil
		}
		resp, err := c.UserRpc.ValidateSingleMessage(ctx, &userrpc.ValidateSingleMessageReq{
			SenderId:   req.SenderId,
			ReceiverId: *req.ReceiverId,
			SessionId:  req.SessionId,
		})
		if err != nil {
			logx.Errorf("realtime: validate single message: %v", err)
			return &validationResult{
				allowed: false,
				reason:  "SERVICE_UNAVAILABLE",
				code:    rtc.ErrorCodeServiceUnavail,
			}
		}
		return &validationResult{
			allowed: resp.Allowed,
			reason:  resp.RejectReason,
			code:    resp.ErrorCode,
		}

	case rtc.SessionTypeGroup:
		resp, err := c.UserRpc.ValidateGroupMessage(ctx, &userrpc.ValidateGroupMessageReq{
			SenderId:  req.SenderId,
			SessionId: req.SessionId,
		})
		if err != nil {
			logx.Errorf("realtime: validate group message: %v", err)
			return &validationResult{
				allowed: false,
				reason:  "消息校验服务暂时不可用",
				code:    rtc.ErrorCodeServiceUnavail,
			}
		}
		return &validationResult{
			allowed: resp.Allowed,
			reason:  resp.RejectReason,
			code:    resp.ErrorCode,
		}

	case rtc.SessionTypeRobot:
		return nil
	}

	return nil
}

func sendError(client *channelmgr.Client, clientMessageID string, code int, message string) {
	payload, _ := json.Marshal(types.MessageErrorResponse{
		Type:            rtc.MessageTypeError,
		ErrorCode:       code,
		ErrorMessage:    message,
		ClientMessageId: clientMessageID,
		Timestamp:       time.Now().UnixMilli(),
	})
	_ = client.Write(payload)
}

func clear(conn *websocket.Conn, c *svc.ServiceContext) {
	userID := c.ChannelManager.RemoveByConn(conn)
	if userID == "" {
		_ = conn.Close()
		return
	}
	if _, err := c.Redis.Hdel(constants.RedisWsServerUri, userID); err != nil {
		logx.Errorf("realtime: remove online state, userId=%s: %v", userID, err)
	}
	_ = conn.Close()
	logx.Infof("realtime: connection closed, userId=%s", userID)
}
