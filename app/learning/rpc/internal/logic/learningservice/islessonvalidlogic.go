package learningservicelogic

import (
	"context"

	"tianji/app/learning/rpc/internal/svc"
	"tianji/app/learning/rpc/learning"

	"github.com/zeromicro/go-zero/core/logx"
)

type IsLessonValidLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewIsLessonValidLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IsLessonValidLogic {
	return &IsLessonValidLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 校验课程是否有效
func (l *IsLessonValidLogic) IsLessonValid(in *learning.IsLessonValidReq) (*learning.IsLessonValidResp, error) {
	// todo: add your logic here and delete this line

	return &learning.IsLessonValidResp{}, nil
}
