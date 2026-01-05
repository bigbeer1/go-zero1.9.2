package snowflakex

import (
	"apps-operations/common/datax"
)

var SnowflakeWorker *Snowflake

func NewSnowFlakeIdString() string {

	if SnowflakeWorker == nil {
		SnowflakeWorker = NewSnowflake(1, 1)
	}

	datax.ToString(SnowflakeWorker.Generate())
	return datax.ToString(SnowflakeWorker.Generate())
}
