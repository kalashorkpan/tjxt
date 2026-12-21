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

type AddLikeRecordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddLikeRecordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddLikeRecordLogic {
	return &AddLikeRecordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// AddLikeRecord 点赞/取消点赞（对齐 Java LikedRecordRedisServiceImpl.addLikeRecord）。
func (l *AddLikeRecordLogic) AddLikeRecord(req *types.LikeRecordFormDTO) error {
	userId := authctx.UserID(l.ctx)
	if userId == 0 {
		return nil
	}

	if req.Liked {
		return l.svcCtx.LikedRecordModel.AddLike(l.ctx, userId, req.BizId, req.BizType)
	}
	return l.svcCtx.LikedRecordModel.RemoveLike(l.ctx, userId, req.BizId, req.BizType)
}
