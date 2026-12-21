// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/exam/api/internal/svc"
	"tianji/app/exam/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CountSubjectNumOfTeacherLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCountSubjectNumOfTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CountSubjectNumOfTeacherLogic {
	return &CountSubjectNumOfTeacherLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// CountSubjectNumOfTeacher 统计各教师题目数。
func (l *CountSubjectNumOfTeacherLogic) CountSubjectNumOfTeacher() (resp *types.ScoreMap, err error) {
	cntMap, err := l.svcCtx.QuestionModel.CountByCreaters(l.ctx)
	if err != nil {
		return nil, err
	}
	m := make(map[int64]int, len(cntMap))
	for k, v := range cntMap {
		m[k] = int(v)
	}
	return &types.ScoreMap{Map: m}, nil
}
