// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryForPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryForPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryForPageLogic {
	return &QueryForPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryForPageLogic) QueryForPage(req *types.CoursePageQuery) (resp *types.CoursePageDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
