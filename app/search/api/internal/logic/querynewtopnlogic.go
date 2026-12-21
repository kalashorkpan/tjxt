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

type QueryNewTopNLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryNewTopNLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryNewTopNLogic {
	return &QueryNewTopNLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryNewTopN 新课推荐，对齐 Java SearchServiceImpl.queryNewTopN：非免费 + 发布时间降序。
func (l *QueryNewTopNLogic) QueryNewTopN() (resp []types.CourseVO, err error) {
	userId := authctx.UserID(l.ctx)
	topNumber := l.svcCtx.Config.TopNumber
	if topNumber <= 0 {
		topNumber = 10
	}

	rows, err := queryTopNCourseOnMarketByFree(l.ctx, userId, l.svcCtx.InterestsModel, l.svcCtx.CourseQueryModel, false, "publish_time", topNumber)
	if err != nil {
		return nil, err
	}
	return buildCourseVOsFromRows(l.ctx, rows, l.svcCtx.SoldQueryModel, l.svcCtx.UserRpc, false, false, topNumber)
}
