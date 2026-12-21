// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckNameExistLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCheckNameExistLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckNameExistLogic {
	return &CheckNameExistLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CheckNameExistLogic) CheckNameExist(name string) (resp *types.NameExistVO, err error) {
	ids, err := l.svcCtx.CourseModel.FindIdsByName(l.ctx, name)
	if err != nil {
		return nil, err
	}
	return &types.NameExistVO{Exist: len(ids) > 0}, nil
}
