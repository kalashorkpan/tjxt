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

// 查询媒体引用信息（对齐 Java CourseInfoController.mediaUserInfo）。
func (l *MediaUseInfoLogic) MediaUseInfo(in *course.MediaUseInfoReq) (*course.MediaUseInfoResp, error) {
	quoteNums, err := l.svcCtx.CourseCatalogueModel.CountByMediaIds(l.ctx, in.GetMediaIds())
	if err != nil {
		return nil, err
	}
	resp := make(map[int64]int32, len(quoteNums))
	for id, n := range quoteNums {
		resp[id] = int32(n)
	}
	return &course.MediaUseInfoResp{QuoteNums: resp}, nil
}
