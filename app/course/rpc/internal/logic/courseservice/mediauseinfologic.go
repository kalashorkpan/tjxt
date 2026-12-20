package courseservicelogic

import (
	"context"

	"tianji/app/course/rpc/course"
	"tianji/app/course/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type MediaUseInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewMediaUseInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MediaUseInfoLogic {
	return &MediaUseInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询媒体引用信息
func (l *MediaUseInfoLogic) MediaUseInfo(in *course.MediaUseInfoReq) (*course.MediaUseInfoResp, error) {
	// todo: add your logic here and delete this line

	return &course.MediaUseInfoResp{}, nil
}
