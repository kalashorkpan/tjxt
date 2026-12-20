// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InfoByTeacherIdsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfoByTeacherIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfoByTeacherIdsLogic {
	return &InfoByTeacherIdsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InfoByTeacherIdsLogic) InfoByTeacherIds() (resp []types.SubNumAndCourseNumDTO, err error) {
	// todo: add your logic here and delete this line

	return
}
