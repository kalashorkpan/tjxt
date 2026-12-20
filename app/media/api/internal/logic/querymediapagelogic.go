// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/media/api/internal/svc"
	"tianji/app/media/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryMediaPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryMediaPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryMediaPageLogic {
	return &QueryMediaPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryMediaPageLogic) QueryMediaPage(req *types.MediaQuery) (resp *types.MediaPageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
