// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"fmt"
	"time"

	"tianji/app/data/api/internal/svc"
	"tianji/app/data/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

const top10DataKeyPrefix = "data:top10:"

type SetTop10DataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetTop10DataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetTop10DataLogic {
	return &SetTop10DataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SetTop10Data 缓存 Top10 数据（按类型）。
func (l *SetTop10DataLogic) SetTop10Data(req *types.Top10DataSetDTO) error {
	// 简化：Top10DataSetDTO 只有 type，这里仅占位更新（数据由外部写入）
	key := fmt.Sprintf("%s%d", top10DataKeyPrefix, req.Type)
	return l.svcCtx.Redis.Set(l.ctx, key, "", 24*time.Hour).Err()
}
