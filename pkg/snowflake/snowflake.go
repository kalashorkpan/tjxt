// Package snowflake 提供分布式唯一 ID 生成，对齐 Java 端 MyBatis-Plus 的雪花 ID 策略。
// 原项目主键由应用层生成（数据库 id 无 AUTO_INCREMENT），Go 端保持同样策略。
package snowflake

import (
	"fmt"
	"sync"

	"github.com/bwmarrin/snowflake"
)

var (
	once    sync.Once
	node    *snowflake.Node
	initErr error
)

// Init 初始化雪花节点。nodeID 取值范围 0~1023，多实例部署时需保证唯一。
func Init(nodeID int64) error {
	once.Do(func() {
		n, err := snowflake.NewNode(nodeID)
		if err != nil {
			initErr = fmt.Errorf("snowflake init node %d: %w", nodeID, err)
			return
		}
		node = n
	})
	return initErr
}

// Next 生成下一个唯一 ID。
func Next() int64 {
	if node == nil {
		// 未显式初始化时用默认节点 1，避免 nil panic
		_ = Init(1)
	}
	return node.Generate().Int64()
}
