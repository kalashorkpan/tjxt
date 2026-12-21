// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetByIdLogic {
	return &GetByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetByIdLogic) GetById(id int64) (resp *types.CourseFullInfoDTO, err error) {
	course, err := l.svcCtx.CourseModel.FindOne(l.ctx, id)
	if err != nil {
		return nil, notFoundErr("课程不存在")
	}
	return &types.CourseFullInfoDTO{Id: course.Id, Name: course.Name}, nil
}
