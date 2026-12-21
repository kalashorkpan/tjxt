// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"encoding/json"

	"tianji/app/data/api/internal/svc"
	"tianji/app/data/api/internal/types"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

type TodayDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTodayDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TodayDataLogic {
	return &TodayDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// TodayData 读取今日数据。
func (l *TodayDataLogic) TodayData() (resp *types.TodayDataVO, err error) {
	b, err := l.svcCtx.Redis.Get(l.ctx, todayDataKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			return &types.TodayDataVO{}, nil
		}
		return nil, err
	}
	var dto types.TodayDataDTO
	if err := json.Unmarshal(b, &dto); err != nil {
		return nil, err
	}
	return &types.TodayDataVO{
		NewUserNum: dto.NewUserNum,
		OrderNum:   dto.OrderNum,
	}, nil
}
