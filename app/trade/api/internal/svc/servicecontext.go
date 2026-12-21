package svc

import (
	"database/sql"

	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
	"tianji/app/course/rpc/client/courseservice"
	"tianji/app/learning/rpc/client/learningservice"
	"tianji/app/pay/rpc/client/payservice"
	"tianji/app/promotion/rpc/client/promotionservice"
	"tianji/app/trade/api/internal/config"
	"tianji/app/trade/model"
)

type ServiceContext struct {
	Config           config.Config
	DB               *sql.DB
	OrderModel       model.OrderModel
	OrderDetailModel model.OrderDetailModel
	CartModel        model.CartModel
	RefundApplyModel model.RefundApplyModel
	CourseRpc        courseservice.CourseService
	PayRpc           payservice.PayService
	LearningRpc      learningservice.LearningService
	PromotionRpc     promotionservice.PromotionService
	AsynqClient      *asynq.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	rawDB, err := conn.RawDB()
	if err != nil {
		panic("trade api: get raw db failed: " + err.Error())
	}

	return &ServiceContext{
		Config:           c,
		DB:               rawDB,
		OrderModel:       model.NewOrderModel(conn, c.Cache),
		OrderDetailModel: model.NewOrderDetailModel(conn, c.Cache),
		CartModel:        model.NewCartModel(conn, c.Cache),
		RefundApplyModel: model.NewRefundApplyModel(conn, c.Cache),
		CourseRpc:        courseservice.NewCourseService(zrpc.MustNewClient(c.CourseRpc)),
		PayRpc:           payservice.NewPayService(zrpc.MustNewClient(c.PayRpc)),
		LearningRpc:      learningservice.NewLearningService(zrpc.MustNewClient(c.LearningRpc)),
		PromotionRpc:     promotionservice.NewPromotionService(zrpc.MustNewClient(c.PromotionRpc)),
		AsynqClient:      asynq.NewClient(c.Asynq.RedisOpt()),
	}
}
