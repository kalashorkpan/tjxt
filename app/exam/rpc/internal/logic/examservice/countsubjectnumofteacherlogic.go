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

// 统计教师题目数
func (l *CountSubjectNumOfTeacherLogic) CountSubjectNumOfTeacher(in *exam.EmptyReq) (*exam.CountSubjectNumOfTeacherResp, error) {
	// todo: add your logic here and delete this line

	return &exam.CountSubjectNumOfTeacherResp{}, nil
}
