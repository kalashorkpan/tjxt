package courseservicelogic

import (
	"context"

	"tianji/app/course/rpc/course"
	"tianji/app/course/rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type InfoByTeacherIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewInfoByTeacherIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfoByTeacherIdsLogic {
	return &InfoByTeacherIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 根据教师id查询学科与课程数量
func (l *InfoByTeacherIdsLogic) InfoByTeacherIds(in *course.InfoByTeacherIdsReq) (*course.InfoByTeacherIdsResp, error) {
	// todo: add your logic here and delete this line

	return &course.InfoByTeacherIdsResp{}, nil
}
