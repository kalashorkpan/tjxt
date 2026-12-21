package examservicelogic

import (
	"context"

	"tianji/app/exam/rpc/exam"
	"tianji/app/exam/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CountSubjectNumOfTeacherLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCountSubjectNumOfTeacherLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CountSubjectNumOfTeacherLogic {
	return &CountSubjectNumOfTeacherLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 统计教师题目数（对齐 Java QuestionServiceImpl.countSubjectNumOfTeacher）。
// 按题目创建者（教师）分组统计。
func (l *CountSubjectNumOfTeacherLogic) CountSubjectNumOfTeacher(in *exam.EmptyReq) (*exam.CountSubjectNumOfTeacherResp, error) {
	nums, err := l.svcCtx.QuestionModel.CountByCreaters(l.ctx)
	if err != nil {
		return nil, err
	}
	resp := make(map[int64]int32, len(nums))
	for id, n := range nums {
		resp[id] = int32(n)
	}
	return &exam.CountSubjectNumOfTeacherResp{Nums: resp}, nil
}
