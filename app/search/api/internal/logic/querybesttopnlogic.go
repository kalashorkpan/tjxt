// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/search/api/internal/svc"
	"tianji/app/search/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryBestTopNLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryBestTopNLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryBestTopNLogic {
	return &QueryBestTopNLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *QueryBestTopNLogic) QueryBestTopN() (resp []types.CourseVO, err error) {
	// todo: add your logic here and delete this line

	return
}
