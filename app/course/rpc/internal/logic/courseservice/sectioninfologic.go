package courseservicelogic

import (
	"context"

	"tianji/app/course/model"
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

// 查询小节信息（对齐 Java CatalogueServiceImpl.querySectionInfoById）。
func (l *SectionInfoLogic) SectionInfo(in *course.SectionInfoReq) (*course.SectionInfoResp, error) {
	cata, err := l.svcCtx.CourseCatalogueModel.FindOne(l.ctx, in.GetId())
	if err != nil {
		if err == model.ErrNotFound {
			return &course.SectionInfoResp{}, nil
		}
		return nil, err
	}
	return &course.SectionInfoResp{Id: cata.Id, Name: cata.Name}, nil
}
