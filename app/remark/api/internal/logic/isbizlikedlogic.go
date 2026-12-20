// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/remark/api/internal/svc"
	"tianji/app/remark/api/internal/types"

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

func (l *IsBizLikedLogic) IsBizLiked(req *types.BizIdsReq) (resp *types.LikedSetDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
