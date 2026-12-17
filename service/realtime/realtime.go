// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"encoding/json"
	"flag"
	"net/http"

	"github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/service/realtime/internal/config"
	"github.com/chanmineom/infinitechat/service/realtime/internal/consumer"
	"github.com/chanmineom/infinitechat/service/realtime/internal/svc"
	"github.com/chanmineom/infinitechat/service/realtime/internal/websocket"

	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/realtime-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)
	defer ctx.Close()

	go websocket.Start(ctx)

	if len(c.Kafka.Brokers) > 0 {
		go startMessageConsumer(c, ctx)
		go startNotificationConsumer(c, ctx)
	} else {
		logx.Error("realtime: kafka brokers empty, push disabled")
	}

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()
	server.AddRoute(rest.Route{
		Method: http.MethodGet,
		Path:   "/health",
		Handler: func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":    200,
				"message": "ok",
				"online":  ctx.ChannelManager.OnlineCount(),
			})
		},
	})

	// fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	logx.Infof("realtime: rest %s:%d, websocket :%d", c.Host, c.Port, c.WebSocket.Port)
	server.Start()
}

func startMessageConsumer(c config.Config, ctx *svc.ServiceContext) {
	handler := consumer.NewMessage(ctx)
	queue := kq.MustNewQueue(kq.KqConf{
		Brokers:    c.Kafka.Brokers,
		Group:      c.Kafka.MessageConsumerGroup,
		Topic:      constants.KafkaTopicMessagePush,
		Offset:     "last",
		Consumers:  4,
		Processors: 4,
	}, handler)
	defer queue.Stop()
	queue.Start()
}

func startNotificationConsumer(c config.Config, ctx *svc.ServiceContext) {
	handler := consumer.NewNotification(ctx)
	queue := kq.MustNewQueue(kq.KqConf{
		Brokers:    c.Kafka.Brokers,
		Group:      c.Kafka.NotificationConsumerGroup,
		Topic:      constants.KafkaTopicSystemNotify,
		Offset:     "last",
		Consumers:  3,
		Processors: 3,
	}, handler)
	defer queue.Stop()
	queue.Start()
}
