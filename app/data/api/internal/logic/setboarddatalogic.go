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

const boardDataKeyPrefix = "data:board:"

type SetBoardDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetBoardDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetBoardDataLogic {
	return &SetBoardDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SetBoardData 缓存看板数据（按类型）。
func (l *SetBoardDataLogic) SetBoardData(req *types.BoardDataSetDTO) error {
	key := fmt.Sprintf("%s%d", boardDataKeyPrefix, req.Type)
	return l.svcCtx.Redis.Set(l.ctx, key, req.Value, 24*time.Hour).Err()
}
