package binan

import (
	"encoding/json"
	"log"
	"strings"
	"webadmin/config"
	"webadmin/model"
)

// 高频开仓
func Hightopen(user *model.User, heyue *model.Heyue) {
	reddata, err := Redisclinet.HGet(Ctx, "coinprice", heyue.Symbol).Result()
	var symbol Symbol

	err = json.Unmarshal([]byte(reddata), &symbol)
	if err != nil {
		log.Println("JSON解析失败:", err)
		return
	}
	if heyue.Is_num >= 1 {
		return
	}

	//做多
	//Logs.Println("reddataprice:", reddata)
	if heyue.Side == 1 && symbol.C < heyue.Highopenprice {
		Logs.Println("做多Symbol:", reddata)
		Logs.Println("heyue:", heyue.Highopenprice)
		Checkadd(user, heyue, 1)
		//做空
	} else if heyue.Side == 2 && symbol.C > heyue.Highopenprice {
		Logs.Println("做空Symbol:", reddata)
		Logs.Println("heyue:", heyue.Highopenprice)
		Checkadd(user, heyue, 1)
	}
}

// 高频交易 平仓
func Hightrading(user *model.User, heyue *model.Heyue, resdata []PositionRisk) (res int) {
	var positionSide string
	if heyue.Side == 1 {
		positionSide = "LONG"
	} else {
		positionSide = "SHORT"
	}

	res = 0
	for _, v := range resdata {
		if v.Symbol == strings.ToUpper(heyue.Symbol) && v.positionSide == positionSide {
			//Logs.Println("Checkheyun resdata  : ", resdata)
			res = 1
			Debug := config.Get("debug")
			if Debug == "true" {
				Logs.Println("扯损平仓: ", heyue.Id, v.UnRealizedProfit, v.InitialMargin)
			}
			if v.MarkPrice < 0 {
				return
			}
			//扯损平仓多
			if heyue.Hightrading == 1 && heyue.Side == 1 && v.MarkPrice < heyue.Highstoplossprice {
				Logs.Println("扯损平仓多: ", v, heyue.Id, v.UnRealizedProfit, v.InitialMargin)
				Stoploss(user, heyue, v)
				return

			}

			//扯损平仓空
			if heyue.Hightrading == 1 && heyue.Side == 2 && v.MarkPrice > heyue.Highstoplossprice {
				Logs.Println("扯损平仓空: ", v, heyue.Id, v.UnRealizedProfit, v.InitialMargin)
				Stoploss(user, heyue, v)
				return

			}

			return
		}

	}
	return
}
