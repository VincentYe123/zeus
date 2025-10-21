package redis

import (
	"context"
	"fmt"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

func ExampleNewRedis() {
	c := Config{
		PoolConfig: &PoolConfig{
			Active:      10,
			Idle:        10,
			IdleTimeout: ctime.Duration(time.Hour * 2),
		},
		DB: 1,
		Endpoint: &EndpointConfig{
			Address: "r-xxxxxxxxxxxxxxxx.redis.rds.aliyuncs.com",
			Port:    6379,
		},
		Auth: "123456",
		Config: &render.Config{
			Stdout:        true,
			StdoutPattern: "[%T] [%t] [%U] [duration: %D] %S  Func: %N  CMD: %n  Args: %J{a}  Reply: %J{r}",
		},
	}

	p := NewRedis(&c)
	reply, err := p.Do(context.Background(), "sismember", "collection", "member").Result()
	if err != nil {
		return
	}
	fmt.Printf("%v\n", reply)
}
