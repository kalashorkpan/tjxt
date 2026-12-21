// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"tianji/app/course/api/internal/svc"
	"tianji/pkg/errcode"
)

type CheckBeforeUpShelfLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCheckBeforeUpShelfLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckBeforeUpShelfLogic {
	return &CheckBeforeUpShelfLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CheckBeforeUpShelfLogic) CheckBeforeUpShelf(id int64) error {
	// 校验课程草稿信息填写进度（step>=5 表示基础/目录/媒资/题目/讲师均已完成）
	draft, err := l.svcCtx.CourseDraftModel.FindOne(l.ctx, id)
	if err != nil {
		return notFoundErr("课程草稿不存在")
	}
	if draft.Step < 5 {
		return errcode.New("课程信息未填写完整，无法上架")
	}
	return nil
}
