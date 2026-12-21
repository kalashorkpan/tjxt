// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AllOfOneLevelLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAllOfOneLevelLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AllOfOneLevelLogic {
	return &AllOfOneLevelLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AllOfOneLevelLogic) AllOfOneLevel() (resp []types.CategoryVO, err error) {
	list, err := l.svcCtx.CategoryModel.ListByLevel(l.ctx, 1)
	if err != nil {
		return nil, err
	}
	return categoryToVOs(list), nil
}
