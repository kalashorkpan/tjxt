-- DTM 子事务屏障表（SAGA/MSG 防悬挂、空补偿、幂等）
-- 官方默认库名 dtm_barrier，表名 barrier；trade/pay 两个服务共用。
CREATE DATABASE IF NOT EXISTS `dtm_barrier` DEFAULT CHARSET utf8mb4;

USE `dtm_barrier`;

CREATE TABLE IF NOT EXISTS `barrier` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `trans_type` varchar(45) NOT NULL DEFAULT '',
  `gid` varchar(128) NOT NULL DEFAULT '',
  `branch_id` varchar(128) NOT NULL DEFAULT '',
  `op` varchar(45) NOT NULL DEFAULT '',
  `barrier_id` varchar(45) NOT NULL DEFAULT '',
  `reason` varchar(45) NOT NULL DEFAULT '',
  `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_barrier` (`gid`, `branch_id`, `barrier_id`, `op`, `reason`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='DTM 子事务屏障';
