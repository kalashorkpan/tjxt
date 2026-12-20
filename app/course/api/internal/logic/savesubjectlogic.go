// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveSubjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveSubjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveSubjectLogic {
	return &SaveSubjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveSubjectLogic) SaveSubject(req *types.CataSubjectListDTO) error {
	// todo: add your logic here and delete this line

	return nil
}
