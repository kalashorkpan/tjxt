// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/search/api/internal/svc"
	"tianji/app/search/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCoursesForPortalLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCoursesForPortalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCoursesForPortalLogic {
	return &QueryCoursesForPortalLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryCoursesForPortalLogic) QueryCoursesForPortal(req *types.CoursePageQuery) (resp *types.CoursePageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
