// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveBaseInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveBaseInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveBaseInfoLogic {
	return &SaveBaseInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveBaseInfoLogic) SaveBaseInfo(req *types.CourseBaseInfoSaveDTO) (resp *types.CourseSaveVO, err error) {
	// todo: add your logic here and delete this line

	return
}
