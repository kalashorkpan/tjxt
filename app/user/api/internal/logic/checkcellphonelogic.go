// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/user/api/internal/svc"
)

type CheckCellphoneLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCheckCellphoneLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckCellphoneLogic {
	return &CheckCellphoneLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CheckCellphoneLogic) CheckCellphone() (resp bool, err error) {
	// todo: add your logic here and delete this line

	return
}
