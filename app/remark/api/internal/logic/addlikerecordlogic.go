// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/remark/api/internal/svc"
	"tianji/app/remark/api/internal/types"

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

func (l *AddLikeRecordLogic) AddLikeRecord(req *types.LikeRecordFormDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
