// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/pkg/errcode"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCourseAndCatalogByIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCourseAndCatalogByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCourseAndCatalogByIdLogic {
	return &QueryCourseAndCatalogByIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryCourseAndCatalogByIdLogic) QueryCourseAndCatalogById(id int64) (resp *types.CourseAndSectionVO, err error) {
	course, err := l.svcCtx.CourseModel.FindOne(l.ctx, id)
	if err != nil {
		return nil, errcode.New("课程不存在")
	}
	return &types.CourseAndSectionVO{CourseId: course.Id, Name: course.Name}, nil
}
