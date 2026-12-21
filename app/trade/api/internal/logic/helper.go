package logic

import (
	"context"
	"database/sql"
	"strconv"
	"strings"

	"tianji/app/course/rpc/course"
	"tianji/app/trade/api/internal/svc"
	"tianji/pkg/errcode"
)

// nullInt64ToInt64 将 sql.NullInt64 转为 int64（无效返回 0）。
func nullInt64ToInt64(v sql.NullInt64) int64 {
	if v.Valid {
		return v.Int64
	}
	return 0
}

// parseIds 解析逗号分隔的 id 字符串为 int64 列表。
func parseIds(s string) ([]int64, error) {
	if strings.TrimSpace(s) == "" {
		return nil, errcode.ErrParamIllegal
	}
	parts := strings.Split(s, ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, errcode.ErrParamIllegal
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, errcode.ErrParamIllegal
	}
	return ids, nil
}

// getOnShelfCourses 查询课程并校验上架 + 未过期（对齐 Java getOnShelfCourse）。
func getOnShelfCourses(ctx context.Context, svcCtx *svc.ServiceContext, courseIds []int64) ([]*course.CourseSimpleInfo, error) {
	resp, err := svcCtx.CourseRpc.GetSimpleInfoList(ctx, &course.GetSimpleInfoListReq{Ids: courseIds})
	if err != nil {
		return nil, err
	}
	list := resp.GetList()
	if len(list) == 0 {
		return nil, errcode.New("课程不存在")
	}
	now := nowUnix()
	for _, c := range list {
		// 检查课程是否上架
		if c.GetStatus() != CourseStatusShelf {
			return nil, errcode.New("课程已下架，不可购买")
		}
		// 检查课程是否过期
		if c.GetPurchaseEndTime() != 0 && c.GetPurchaseEndTime() < now {
			return nil, errcode.New("课程已过购买有效期")
		}
	}
	return list, nil
}
