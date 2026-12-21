// Package model 提供点赞（liked record）的 Redis 存储实现。
// 对齐 Java LikedRecordRedisServiceImpl 的 Redis 结构：
//   - Set：likes:{bizType}:{bizId} -> 点赞该业务的用户 id 集合（SADD/SREM/SISMEMBER）
//   - ZSet：likes-times:{bizType} -> 业务 id -> 点赞总数（score）
package model

import (
	"context"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
)

// Redis key 前缀（对齐 Java RedisConstants）。
const (
	likeBizKeyPrefix    = "likes:"       // Set：点赞用户集合
	likesTimesKeyPrefix = "likes-times:" // ZSet：业务点赞总数
)

// LikedRecordModel 点赞记录模型（Redis 实现）。
type LikedRecordModel interface {
	// AddLike 点赞：将 userId 加入业务点赞集合，并同步点赞总数。
	AddLike(ctx context.Context, userId, bizId int64, bizType string) error
	// RemoveLike 取消点赞：将 userId 移出业务点赞集合，并同步点赞总数。
	RemoveLike(ctx context.Context, userId, bizId int64, bizType string) error
	// IsBizLiked 判断一批业务 id 中哪些被该用户点赞，返回已点赞的 bizId 集合。
	IsBizLiked(ctx context.Context, userId int64, bizType string, bizIds []int64) ([]int64, error)
	// IsBizLikedAny 忽略业务类型，判断一批业务 id 中哪些被该用户点赞（scan 通配 key）。
	IsBizLikedAny(ctx context.Context, userId int64, bizIds []int64) ([]int64, error)
}

type likedRecordModel struct {
	rdb *redis.Client
}

// NewLikedRecordModel 创建点赞记录模型。
func NewLikedRecordModel(rdb *redis.Client) LikedRecordModel {
	return &likedRecordModel{rdb: rdb}
}

// likeBizKey 业务点赞集合 key：likes:{bizType}:{bizId}
func likeBizKey(bizType string, bizId int64) string {
	return fmt.Sprintf("%s%s:%d", likeBizKeyPrefix, bizType, bizId)
}

// likesTimesKey 业务点赞总数 zset key：likes-times:{bizType}
func likesTimesKey(bizType string) string {
	return likesTimesKeyPrefix + bizType
}

// syncLikeTimes 统计业务点赞总数并写入 ZSet。
func (m *likedRecordModel) syncLikeTimes(ctx context.Context, bizType string, bizId int64) error {
	size, err := m.rdb.SCard(ctx, likeBizKey(bizType, bizId)).Result()
	if err != nil {
		return err
	}
	return m.rdb.ZAdd(ctx, likesTimesKey(bizType), redis.Z{
		Score:  float64(size),
		Member: strconv.FormatInt(bizId, 10),
	}).Err()
}

// AddLike 点赞。
func (m *likedRecordModel) AddLike(ctx context.Context, userId, bizId int64, bizType string) error {
	key := likeBizKey(bizType, bizId)
	added, err := m.rdb.SAdd(ctx, key, strconv.FormatInt(userId, 10)).Result()
	if err != nil {
		return err
	}
	// 幂等：未新增（已点过赞）则跳过总数同步
	if added == 0 {
		return nil
	}
	return m.syncLikeTimes(ctx, bizType, bizId)
}

// RemoveLike 取消点赞。
func (m *likedRecordModel) RemoveLike(ctx context.Context, userId, bizId int64, bizType string) error {
	key := likeBizKey(bizType, bizId)
	removed, err := m.rdb.SRem(ctx, key, strconv.FormatInt(userId, 10)).Result()
	if err != nil {
		return err
	}
	if removed == 0 {
		return nil
	}
	return m.syncLikeTimes(ctx, bizType, bizId)
}

// IsBizLiked 判断一批业务 id 中哪些被该用户点赞。
func (m *likedRecordModel) IsBizLiked(ctx context.Context, userId int64, bizType string, bizIds []int64) ([]int64, error) {
	result := make([]int64, 0, len(bizIds))
	for _, bizId := range bizIds {
		member, err := m.rdb.SIsMember(ctx, likeBizKey(bizType, bizId), strconv.FormatInt(userId, 10)).Result()
		if err != nil {
			return nil, err
		}
		if member {
			result = append(result, bizId)
		}
	}
	return result, nil
}

// IsBizLikedAny 忽略业务类型，判断一批业务 id 中哪些被该用户点赞。
// 通过 SCAN 匹配 likes:*:{bizId} 通配 key（对齐 Java 的 LIKE_BIZ_KEY_PREFIX + "*" + ":" + bizId）。
func (m *likedRecordModel) IsBizLikedAny(ctx context.Context, userId int64, bizIds []int64) ([]int64, error) {
	result := make([]int64, 0, len(bizIds))
	userStr := strconv.FormatInt(userId, 10)
	for _, bizId := range bizIds {
		pattern := fmt.Sprintf("%s*:%d", likeBizKeyPrefix, bizId)
		// SCAN 匹配通配 key
		iter := m.rdb.Scan(ctx, 0, pattern, 100).Iterator()
		found := false
		for iter.Next(ctx) {
			key := iter.Val()
			member, err := m.rdb.SIsMember(ctx, key, userStr).Result()
			if err != nil {
				return nil, err
			}
			if member {
				found = true
				break
			}
		}
		if err := iter.Err(); err != nil {
			return nil, err
		}
		if found {
			result = append(result, bizId)
		}
	}
	return result, nil
}
