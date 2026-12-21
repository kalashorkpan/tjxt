// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/search/api/internal/svc"
	"tianji/app/search/api/internal/types"
	"tianji/pkg/authctx"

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

// QueryBestTopN 精品好课，对齐 Java SearchServiceImpl.queryBestTopN：非免费 + 销量降序。
func (l *QueryBestTopNLogic) QueryBestTopN() (resp []types.CourseVO, err error) {
	userId := authctx.UserID(l.ctx)
	topNumber := l.svcCtx.Config.TopNumber
	if topNumber <= 0 {
		topNumber = 10
	}

	rows, err := queryTopNCourseOnMarketByFree(l.ctx, userId, l.svcCtx.InterestsModel, l.svcCtx.CourseQueryModel, false, "sold", topNumber)
	if err != nil {
		return nil, err
	}
	return buildCourseVOsFromRows(l.ctx, rows, l.svcCtx.SoldQueryModel, l.svcCtx.UserRpc, true, false, topNumber)
}
