// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"context"
	"fmt"
	"time"

	"github.com/chanmineom/infinitechat/common/constants"
	"github.com/chanmineom/infinitechat/service/realtime/internal/channelmgr"
	"github.com/chanmineom/infinitechat/service/realtime/internal/config"
	"github.com/chanmineom/infinitechat/service/user/rpc/userrpc"
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type ServiceContext struct {
	Config config.Config

	Redis          *redis.Redis
	ChannelManager *channelmgr.Manager

	StorePusher             *kq.Pusher
	MessagePusher           *kq.Pusher
	NotificationStorePusher *kq.Pusher

	EtcdClient *clientv3.Client
	UserRpc    userrpc.UserRpc
}

func NewServiceContext(c config.Config) *ServiceContext {
	rdb := redis.MustNewRedis(c.Redis)

	var store, message, notification *kq.Pusher
	if len(c.Kafka.Brokers) > 0 {
		store = kq.NewPusher(c.Kafka.Brokers, constants.KafkaTopicMessageStore)
		message = kq.NewPusher(c.Kafka.Brokers, constants.KafkaTopicMessagePush)
		notification = kq.NewPusher(c.Kafka.Brokers, constants.KafkaTopicNotificationStore)
	}

	var etcdClient *clientv3.Client
	if len(c.Etcd.Endpoints) > 0 {
		cli, err := clientv3.New(clientv3.Config{
			Endpoints:   c.Etcd.Endpoints,
			DialTimeout: 5 * time.Second,
		})
		if err != nil {
			logx.Errorf("realtime: connect etcd: %v", err)
		} else {
			etcdClient = cli
			registerNode(cli, c)
		}
	}
	return &ServiceContext{
		Config:                  c,
		Redis:                   rdb,
		ChannelManager:          channelmgr.New(),
		StorePusher:             store,
		MessagePusher:           message,
		NotificationStorePusher: notification,
		EtcdClient:              etcdClient,
		UserRpc:                 userrpc.NewUserRpc(zrpc.MustNewClient(c.UserRpc)),
	}
}

// Close 释放 etcd 客户端（若已创建）。
func (s *ServiceContext) Close() {
	if s.EtcdClient != nil {
		_ = s.EtcdClient.Close()
	}
}

// registerNode 以租约方式将 ws://publicIP:port/path 写入 etcd。
func registerNode(cli *clientv3.Client, c config.Config) {
	addr := fmt.Sprintf("%s:%d", c.Etcd.PublicIP, c.WebSocket.Port)
	key := fmt.Sprintf("%s/%s", c.Etcd.Prefix, addr)

	lease, err := cli.Grant(context.Background(), 30)
	if err != nil {
		logx.Errorf("realtime: etcd grant: %v", err)
		return
	}
	if _, err := cli.Put(context.Background(), key, addr, clientv3.WithLease(lease.ID)); err != nil {
		logx.Errorf("realtime: etcd put: %v", err)
		return
	}
	ch, err := cli.KeepAlive(context.Background(), lease.ID)
	if err != nil {
		logx.Errorf("realtime: etcd keepalive: %v", err)
		return
	}
	go func() {
		for range ch {

		}
		logx.Errorf("realtime: etcd keepalive closed, registration may be stale")
	}()
	logx.Infof("realtime: registered key=%s addr=%s", key, addr)
}
