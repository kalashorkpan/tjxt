// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/promotion/api/internal/svc"
)

type QueryDiscountRulesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryDiscountRulesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDiscountRulesLogic {
	return &QueryDiscountRulesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryDiscountRulesLogic) QueryDiscountRules() (resp []string, err error) {
	// todo: add your logic here and delete this line

	return
}
