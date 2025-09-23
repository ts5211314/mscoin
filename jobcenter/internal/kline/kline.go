package kline

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"mscoin-common/tools"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

var secretKey = "004148A48D9335E147963C6F5B9C4E63"

type kline struct {
	wg sync.WaitGroup
	c  OkxConfig
}

type OkxConfig struct {
	ApiKey    string
	SecretKey string
	Pass      string
	Host      string
	Proxy     string
}

type OkxResult struct {
	Code string   `json:"code"`
	Msg  string   `json:"msg"`
	Dtat []string `json:"data"`
}

func (k *kline) Do(period string) {
	k.wg.Add((2))
	go k.getKlineData("BTC-USDT", period)
	go k.getKlineData("ETH-USDT", period)
	k.wg.Wait()
}

func (k *kline) getKlineData(instId string, period string) {
	api := k.c.Host + "/api/v5/market/candles?" + instId + "&bar=" + period

	timestamp := tools.ISO(time.Now())
	sha256 := tools.ComputeHmacSha256(timestamp+api, secretKey)
	sign := base64.StdEncoding.EncodeToString([]byte(sha256))
	header := make(map[string]string)
	header["OK-ACCESS-KEY"] = k.c.ApiKey
	header["OK-ACCESS-SIGN"] = sign
	header["OK-ACCESS-TIMESTAMP"] = timestamp
	header["OK-ACCESS-PASSPHRASE"] = k.c.Pass
	resp, err := tools.GetWithHeader(api, header, k.c.Proxy)
	if err != nil {
		logx.Info(err)
	} else {
		logx.Info(string(resp))
		k.wg.Done()
		return
	}
	var result = &OkxResult{}
	err = json.Unmarshal(resp, result)
	if err != nil {
		log.Println(err)
		k.wg.Done()
		return
	}
}
func NewKline(
	c OkxConfig,

) *kline {
	return &kline{
		c: c,
	}
}
