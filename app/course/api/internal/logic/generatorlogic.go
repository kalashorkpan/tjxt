// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"

	"tianji/app/course/api/internal/svc"
	"tianji/app/course/api/internal/types"
	"tianji/pkg/snowflake"

	"github.com/zeromicro/go-zero/core/logx"
)

type GeneratorLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGeneratorLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GeneratorLogic {
	return &GeneratorLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GeneratorLogic) Generator() (resp *types.CourseCataIdVO, err error) {
	// 生成一个占位课程草稿 id（供前端后续保存基本信息使用）
	id := snowflake.Next()
	return &types.CourseCataIdVO{Id: id}, nil
}
