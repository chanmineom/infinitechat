package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/logx"
)

// PusherManager 为每个 topic 管理一个 pusher。
type PusherManager struct {
	pushers map[string]*kq.Pusher
}

// NewPusherManager 为给定的 topic 创建 pusher。
func NewPusherManager(brokers, topics []string) *PusherManager {
	m := &PusherManager{
		pushers: make(map[string]*kq.Pusher, len(topics)),
	}
	for _, topic := range topics {
		m.pushers[topic] = kq.NewPusher(brokers, topic)
	}
	return m
}

// Push 发布不带分区键的 JSON 载荷。
func (m *PusherManager) Push(ctx context.Context, topic string, payload any) error {
	return m.send(ctx, topic, "", payload)
}

// KPush 发布带分区键的 JSON 载荷，保证同一 key 的消息顺序。
func (m *PusherManager) KPush(ctx context.Context, topic, key string, payload any) error {
	return m.send(ctx, topic, key, payload)
}

func (m *PusherManager) send(ctx context.Context, topic, key string, payload any) error {
	pusher, ok := m.pushers[topic]
	if !ok {
		return fmt.Errorf("kafka: no pusher for topic %q", topic)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("kafka: marshal payload: %w", err)
	}
	if key == "" {
		err = pusher.Push(ctx, string(data))
	} else {
		err = pusher.KPush(ctx, key, string(data))
	}
	if err != nil {
		logx.WithContext(ctx).Errorf("kafka push failed, topic=%s key=%s: %v", topic, key, err)
		return err
	}
	return nil
}

// Close 关闭所有 pusher。
func (m *PusherManager) Close() {
	for topic, pusher := range m.pushers {
		if err := pusher.Close(); err != nil {
			logx.Errorf("close kafka pusher %s: %v", topic, err)
		}
	}
}
