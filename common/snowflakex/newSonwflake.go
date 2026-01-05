package snowflakex

import (
	"apps-operations/common/logx"
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"sync"
	"time"
)

// Snowflake 雪花算法结构体
type Snowflake struct {
	mu            sync.Mutex
	startTime     int64
	workerID      int64
	dataCenterID  int64
	sequence      int64
	lastTimestamp int64
}

var SnowflakeManager *RedisWorkerIDManager

// RedisWorkerIDManager 基于Redis的工作节点ID管理器
type RedisWorkerIDManager struct {
	redisClient *redis.Client
	keyPrefix   string
	maxWorkers  int64
}

func NewSnowFlakeRedis(redis *redis.Client, keyPrefix string, maxWorkers int64) error {
	// 初始化Redis管理器
	SnowflakeManager = NewRedisWorkerIDManager(redis, keyPrefix, maxWorkers)

	// 获取worker ID
	dataCenterID := int64(1)
	workerID, err := SnowflakeManager.GetWorkerID(dataCenterID)
	if err != nil {
		return fmt.Errorf("Get SnowFlake worker id error: %v", err)
	}

	// 创建雪花算法实例
	SnowflakeWorker = NewSnowflake(dataCenterID, workerID)

	return nil

}

// NewRedisWorkerIDManager 创建Redis工作节点ID管理器
func NewRedisWorkerIDManager(redis *redis.Client, keyPrefix string, maxWorkers int64) *RedisWorkerIDManager {
	return &RedisWorkerIDManager{
		redisClient: redis,
		keyPrefix:   keyPrefix,
		maxWorkers:  maxWorkers,
	}
}

// GetWorkerID 获取或分配工作节点ID
func (m *RedisWorkerIDManager) GetWorkerID(dataCenterID int64) (int64, error) {

	// 尝试获取可用的worker ID
	for workerID := int64(0); workerID < m.maxWorkers; workerID++ {
		ctx, _ := context.WithTimeout(context.Background(), 180*time.Second)
		key := fmt.Sprintf("%s:dc:%d:worker:%d", m.keyPrefix, dataCenterID, workerID)

		// 使用SETNX尝试获取锁
		result, err := m.redisClient.SetNX(ctx, key, "1", 30*time.Second).Result()
		if err != nil {
			return -1, err
		}

		if result {
			// 获取成功，启动续期goroutine
			go m.keepAlive(key, 180*time.Second)
			return workerID, nil
		}
	}

	return -1, errors.New("no available worker ID")
}

// keepAlive 保持worker ID活跃状态
func (m *RedisWorkerIDManager) keepAlive(key string, ttl time.Duration) {
	ticker := time.NewTicker(ttl / 2)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := m.redisClient.Expire(ctx, key, ttl).Result()
		if err != nil {
			logx.Errorf("Failed to renew worker ID %s: %v", key, err)
			return
		}
	}
}

// NewSnowflake 创建雪花算法实例
func NewSnowflake(dataCenterID, workerID int64) *Snowflake {

	// 设置起始时间戳（2020-01-01 00:00:00）
	startTime := int64(1577808000000)

	return &Snowflake{
		startTime:    startTime,
		workerID:     workerID,
		dataCenterID: dataCenterID,
		sequence:     0,
	}
}

// Generate 生成唯一ID
func (s *Snowflake) Generate() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentTimestamp := time.Now().UnixMilli()

	if currentTimestamp == s.lastTimestamp {
		s.sequence = (s.sequence + 1) & 4095 // 4095 = 0xFFF
		if s.sequence == 0 {
			// 当前毫秒序列号用尽，等待下一毫秒
			for currentTimestamp <= s.lastTimestamp {
				currentTimestamp = time.Now().UnixMilli()
			}
		}
	} else {
		s.sequence = 0
	}

	s.lastTimestamp = currentTimestamp

	// 组合生成ID
	id := ((currentTimestamp - s.startTime) << 22) |
		(s.dataCenterID << 17) |
		(s.workerID << 12) |
		s.sequence

	return id
}
