// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"fmt"

	"tianji/app/data/api/internal/svc"
	"tianji/app/data/api/internal/types"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

type BoardDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBoardDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BoardDataLogic {
	return &BoardDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// BoardData 读取看板数据（取第一个类型）。
func (l *BoardDataLogic) BoardData(req *types.BoardDataReq) (resp *types.EchartsVO, err error) {
	title := ""
	if len(req.Types) > 0 {
		title = fmt.Sprintf("看板%d", req.Types[0])
	}
	val := ""
	if len(req.Types) > 0 {
		key := fmt.Sprintf("%s%d", boardDataKeyPrefix, req.Types[0])
		val, err = l.svcCtx.Redis.Get(l.ctx, key).Result()
		if err != nil && err != redis.Nil {
			return nil, err
		}
	}
	return &types.EchartsVO{Title: title, Data: val}, nil
}
