package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ NoticeTaskTargetModel = (*customNoticeTaskTargetModel)(nil)

type (
	// NoticeTaskTargetModel is an interface to be customized, add more methods here,
	// and implement the added methods in customNoticeTaskTargetModel.
	NoticeTaskTargetModel interface {
		noticeTaskTargetModel
	}

	customNoticeTaskTargetModel struct {
		*defaultNoticeTaskTargetModel
	}
)

// NewNoticeTaskTargetModel returns a model for the database table.
func NewNoticeTaskTargetModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) NoticeTaskTargetModel {
	return &customNoticeTaskTargetModel{
		defaultNoticeTaskTargetModel: newNoticeTaskTargetModel(conn, c, opts...),
	}
}
