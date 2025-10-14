package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	Mysql      MysqlConfig
	CacheRedis cache.CacheConf
	Captcha    CaptchaConf
	JWT        AuthConfig
	MarketRpc  zrpc.RpcClientConf
}
type AuthConfig struct {
	AccessSecret string
	AccessExpire int64
}
type MysqlConfig struct {
	DataSource string
}

type CaptchaConf struct {
	Vid string
	Key string
}
