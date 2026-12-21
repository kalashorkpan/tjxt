// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/remark/api/internal/svc"
	"tianji/app/remark/api/internal/types"
	"tianji/pkg/authctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type IsBizLikedLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewIsBizLikedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IsBizLikedLogic {
	return &IsBizLikedLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// IsBizLiked 批量查询点赞状态（对齐 Java LikedRecordRedisServiceImpl.isBizLiked）。
func (l *IsBizLikedLogic) IsBizLiked(req *types.BizIdsReq) (resp *types.LikedSetDTO, err error) {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return &types.LikedSetDTO{Set: []int64{}}, nil
	}
	liked, err := l.svcCtx.LikedRecordModel.IsBizLikedAny(l.ctx, userId, req.BizIds)
	if err != nil {
		return nil, err
	}
	return &types.LikedSetDTO{Set: liked}, nil
}
