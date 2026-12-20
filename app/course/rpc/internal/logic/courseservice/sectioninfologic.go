package courseservicelogic

import (
	"context"

	"tianji/app/course/rpc/course"
	"tianji/app/course/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SectionInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSectionInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SectionInfoLogic {
	return &SectionInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询小节信息
func (l *SectionInfoLogic) SectionInfo(in *course.SectionInfoReq) (*course.SectionInfoResp, error) {
	// todo: add your logic here and delete this line

	return &course.SectionInfoResp{}, nil
}
