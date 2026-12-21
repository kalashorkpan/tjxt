// Package mqx 封装 RabbitMQ（amqp091-go）连接、发布与消费，对齐 Java RabbitMQ 的异步解耦职责。
package mqx

import (
	"context"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	// Exchange 业务 topic 交换机，durable。
	Exchange = "tianji.topic"
	// QueueLesson 学习课表事件队列（报名/退课）。
	QueueLesson = "tianji.lesson.event"
	// RoutingLessonEnroll 报名成功路由键。
	RoutingLessonEnroll = "lesson.enroll"
	// RoutingLessonDelete 退课路由键。
	RoutingLessonDelete = "lesson.delete"
)

// Conf RabbitMQ 连接配置。
type Conf struct {
	URL string // amqp://user:pass@host:5672/
}

// Publisher 消息发布者，持有可复用的连接与 channel。
type Publisher struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

// NewPublisher 建立连接并声明拓扑（交换机 + 队列 + 绑定）。
func NewPublisher(url string) (*Publisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}
	if err := declareTopology(ch); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}
	return &Publisher{conn: conn, ch: ch}, nil
}

// Publish 发布一条持久化消息到指定 routing key。
func (p *Publisher) Publish(ctx context.Context, routingKey string, body []byte) error {
	return p.ch.PublishWithContext(ctx,
		Exchange, routingKey,
		false, false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
			Timestamp:    time.Now(),
		})
}

// Close 关闭连接。
func (p *Publisher) Close() error {
	_ = p.ch.Close()
	return p.conn.Close()
}

// Consume 消费指定队列，逐条交给 handler；handler 返回 error 时拒绝并重试入队。
// routingKey 为消息的路由键，供handler按事件类型分发。该函数阻塞，建议在 goroutine 中调用。
func Consume(url string, handler func(ctx context.Context, routingKey string, body []byte) error) error {
	conn, err := amqp.Dial(url)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	if err := declareTopology(ch); err != nil {
		return err
	}
	if err := ch.Qos(1, 0, false); err != nil {
		return err
	}
	msgs, err := ch.Consume(QueueLesson, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for msg := range msgs {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := handler(ctx, msg.RoutingKey, msg.Body)
		cancel()
		if err != nil {
			_ = msg.Nack(false, true) // 重试入队
			continue
		}
		_ = msg.Ack(false)
	}
	return fmt.Errorf("rabbitmq consume loop ended")
}

// declareTopology 声明交换机、队列及其绑定（幂等）。
func declareTopology(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(QueueLesson, true, false, false, false, nil); err != nil {
		return err
	}
	for _, key := range []string{RoutingLessonEnroll, RoutingLessonDelete} {
		if err := ch.QueueBind(QueueLesson, key, Exchange, false, nil); err != nil {
			return err
		}
	}
	return nil
}
