// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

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

func (l *QueryCourseAndCatalogByIdLogic) QueryCourseAndCatalogById() (resp *types.CourseAndSectionVO, err error) {
	// todo: add your logic here and delete this line

	return
}
