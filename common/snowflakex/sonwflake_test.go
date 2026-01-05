package snowflakex

import (
	"fmt"
	"testing"
)

func TestSonwFlake(t *testing.T) {
	for i := 0; i < 10; i++ {
		fmt.Println(NewSnowFlakeIdString())
	}
}
