// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/search/api/internal/svc"
	"tianji/app/search/api/internal/types"
	"tianji/app/search/model"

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

// QueryCoursesForPortal 用户端课程搜索分页，对齐 Java SearchServiceImpl.queryCoursesForPortal。
// 方案A：将 ES matchPhraseQuery(name) + 分类/免费/类型/状态过滤 + 排序 + 分页 翻译为 SQL。
func (l *QueryCoursesForPortalLogic) QueryCoursesForPortal(req *types.CoursePageQuery) (resp *types.CoursePageDTO, err error) {
	// 默认分页
	if req.PageNo <= 0 {
		req.PageNo = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	// 1. 组装查询条件
	cond := model.CourseQueryCond{
		Keyword:       req.Keyword,
		CategoryIdLv1: req.CategoryIdLv1,
		CategoryIdLv2: req.CategoryIdLv2,
		CategoryIdLv3: req.CategoryIdLv3,
		Status:        req.Status,
		Type:          req.Type,
	}
	// free: -1 表示不过滤（前端可能传 -1），0付费/1免费则过滤
	if req.Free == 0 || req.Free == 1 {
		f := req.Free
		cond.Free = &f
	}

	// 2. 统计总数
	total, err := l.svcCtx.CourseQueryModel.CountByCond(l.ctx, cond)
	if err != nil {
		return nil, err
	}
	// 3. 总页数
	pages := (total + int64(req.PageSize) - 1) / int64(req.PageSize)
	if total == 0 {
		return &types.CoursePageDTO{Total: 0, Pages: 0, List: []types.CourseVO{}}, nil
	}

	// 4. 分页查询（销量排序需特殊处理）
	var rows []*model.CourseRow
	if req.SortBy == "sold" {
		// 销量排序：先查全部匹配课程，再按销量内存排序分页（数据量可控）
		rows, err = l.svcCtx.CourseQueryModel.PageQuery(l.ctx, cond, "", false, req.PageNo, req.PageSize)
		if err != nil {
			return nil, err
		}
		rows, err = l.sortBySold(rows, req.IsAsc)
		if err != nil {
			return nil, err
		}
	} else {
		rows, err = l.svcCtx.CourseQueryModel.PageQuery(l.ctx, cond, req.SortBy, req.IsAsc, req.PageNo, req.PageSize)
		if err != nil {
			return nil, err
		}
	}

	// 5. 补充销量 + 讲师 → VO
	vos, err := fillCourseVOs(l.ctx, rows, l.svcCtx.SoldQueryModel, l.svcCtx.UserRpc)
	if err != nil {
		return nil, err
	}

	return &types.CoursePageDTO{Total: total, Pages: pages, List: vos}, nil
}

// sortBySold 按销量排序当前页（内存排序，对齐 ES sold 排序语义）。
func (l *QueryCoursesForPortalLogic) sortBySold(rows []*model.CourseRow, isAsc bool) ([]*model.CourseRow, error) {
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.Id)
	}
	soldMap, err := l.svcCtx.SoldQueryModel.QuerySoldByCourseIds(l.ctx, ids)
	if err != nil {
		return rows, err
	}
	// 冒泡排序（课程数≤pageSize，性能可接受）
	for i := 0; i < len(rows); i++ {
		for j := i + 1; j < len(rows); j++ {
			if isAsc {
				if soldMap[rows[j].Id] < soldMap[rows[i].Id] {
					rows[i], rows[j] = rows[j], rows[i]
				}
			} else {
				if soldMap[rows[j].Id] > soldMap[rows[i].Id] {
					rows[i], rows[j] = rows[j], rows[i]
				}
			}
		}
	}
	return rows, nil
}
