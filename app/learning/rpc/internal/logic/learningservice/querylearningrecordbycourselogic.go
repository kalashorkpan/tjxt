package learningservicelogic

import (
	"context"

	"tianji/app/learning/rpc/internal/svc"
	"tianji/app/learning/rpc/learning"

	"github.com/zeromicro/go-zero/core/logx"
)

type QueryLearningRecordByCourseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryLearningRecordByCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryLearningRecordByCourseLogic {
	return &QueryLearningRecordByCourseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询课程学习记录
func (l *QueryLearningRecordByCourseLogic) QueryLearningRecordByCourse(in *learning.QueryLearningRecordByCourseReq) (*learning.QueryLearningRecordByCourseResp, error) {
	// todo: add your logic here and delete this line

	return &learning.QueryLearningRecordByCourseResp{}, nil
}
