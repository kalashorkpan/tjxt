// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/data/api/internal/svc"
	"tianji/app/data/api/internal/types"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetTop10DataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTop10DataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTop10DataLogic {
	return &GetTop10DataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// GetTop10Data 读取 Top10 数据（取 type=1 的列表）。
func (l *GetTop10DataLogic) GetTop10Data() (resp *types.Top10DataVO, err error) {
	key := top10DataKeyPrefix + "1"
	val, err := l.svcCtx.Redis.Get(l.ctx, key).Result()
	if err != nil && err != redis.Nil {
		return nil, err
	}
	return &types.Top10DataVO{List: val}, nil
}
