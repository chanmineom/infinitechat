package scheduler

import (
	"context"
	"strconv"
	"time"

	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/constants"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/pkg/script"
	"github.com/chanmineom/infinitechat/service/redpacket/api/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	lockKey           = "lock:expiration-dispatcher"
	lockExpireSeconds = 1
)

// Start 每秒扫描一次，并阻塞直到 ctx 被取消。
func Start(ctx context.Context, c *svc.ServiceContext) {
	if c.Kafka == nil {
		logx.Errorf("kafka pusher not initialised, expiration dispatcher disabled")
		return
	}

	scan := redis.NewScript(script.ScanExpired)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			dispatch(ctx, c, scan)
		}
	}
}

func dispatch(ctx context.Context, c *svc.ServiceContext, scan *redis.Script) {
	defer func() {
		if r := recover(); r != nil {
			logx.Errorf("expiration dispatcher panic: %v", r)
		}
	}()

	lock := redis.NewRedisLock(c.Redis, lockKey)
	lock.SetExpire(lockExpireSeconds)
	acquired, err := lock.AcquireCtx(ctx)
	if err != nil || !acquired {
		return
	}
	defer lock.ReleaseCtx(ctx)

	cfg := c.Config.ExpirationDispatcher
	batchSize := cfg.BatchSize
	if batchSize <= 0 {
		batchSize = 500
	}
	maxBatches := cfg.MaxBatchesPerTick
	if maxBatches <= 0 {
		maxBatches = 5
	}
	budget := cfg.TimeBudgetMs
	if budget <= 0 {
		budget = 400
	}

	start := time.Now().UnixMilli()
	batches := 0
	total := 0

	for batches < maxBatches && time.Now().Unix()-start < budget {
		value, err := c.Redis.ScriptRunCtx(ctx, scan, []string{constants.ExpireZSet}, "0", strconv.Itoa(batchSize))
		if err != nil {
			logx.Errorf("scan expired red packets: %v", err)
			break
		}

		ids := toStrings(value)
		if len(ids) == 0 {
			break
		}
		for _, id := range ids {
			if err := c.Kafka.KPush(ctx, constants.TopicRedpacketExpiration, id, id); err != nil {
				logx.Errorf("publish expiration event for %s: %v", id, err)
			}
		}

		total += len(ids)
		batches++
		if len(ids) < batchSize {
			break
		}
	}

	if total > 0 {
		logx.Infof("expiration scan done, expired=%d batches=%d cost=%dms", total, batches, time.Now().UnixMilli()-start)
	}
}

func toStrings(value any) []string {
	list, ok := value.([]any)
	if !ok {
		return nil
	}
	result := make([]string, 0, len(list))
	for _, item := range list {
		switch v := item.(type) {
		case string:
			result = append(result, v)
		case []byte:
			result = append(result, string(v))
		}
	}
	return result
}
