// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/search/api/internal/svc"
)

type HandleCoursesDownLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHandleCoursesDownLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleCoursesDownLogic {
	return &HandleCoursesDownLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HandleCoursesDownLogic) HandleCoursesDown(courseIds []int64) error {
	// 方案A：无 ES 索引，课程下架数据已实时存在于 course 库，无需补偿同步。
	// 保留接口以兼容前端/管理端调用。
	return nil
}
