// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/user/api/internal/svc"
	"tianji/app/user/model"

	"github.com/zeromicro/go-zero/core/logx"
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

// CheckCellphone 校验手机号是否可用（不存在则为可用 true）。
func (l *CheckCellphoneLogic) CheckCellphone(cellPhone string) (resp bool, err error) {
	_, err = l.svcCtx.UserModel.FindOneByCellPhone(l.ctx, cellPhone)
	if err == model.ErrNotFound {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, nil
}
