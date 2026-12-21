// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"strconv"

	"tianji/app/search/api/internal/svc"
	"tianji/app/search/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryCourseByCateIdLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryCourseByCateIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryCourseByCateIdLogic {
	return &QueryCourseByCateIdLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// QueryCourseByCateId 根据二级分类 id 查询课程 TOP10，对齐 Java SearchServiceImpl.queryCourseByCateId。
// 免费不限，按发布时间降序。
func (l *QueryCourseByCateIdLogic) QueryCourseByCateId(id string) (resp []types.CourseVO, err error) {
	cateLv2Id, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return []types.CourseVO{}, nil
	}

	rows, err := l.svcCtx.CourseQueryModel.QueryTopN(l.ctx, []int64{cateLv2Id}, nil, "publish_time", false, 10)
	if err != nil {
		return nil, err
	}
	return fillCourseVOs(l.ctx, rows, l.svcCtx.SoldQueryModel, l.svcCtx.UserRpc)
}
