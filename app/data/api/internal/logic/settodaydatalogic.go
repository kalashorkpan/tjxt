// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"encoding/json"
	"time"

	"tianji/app/data/api/internal/svc"
	"tianji/app/data/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

const todayDataKey = "data:today"

type SetTodayDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetTodayDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetTodayDataLogic {
	return &SetTodayDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SetTodayData 缓存今日数据（Mock 看板数据）。
func (l *SetTodayDataLogic) SetTodayData(req *types.TodayDataDTO) error {
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}
	return l.svcCtx.Redis.Set(l.ctx, todayDataKey, b, 24*time.Hour).Err()
}
