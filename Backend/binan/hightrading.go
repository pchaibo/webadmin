package binan

import (
	"strings"
	"webadmin/config"
	"webadmin/model"
)

// 高频交易 开仓平仓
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

			//收益平仓空
			if heyue.Side == 2 && v.MarkPrice > heyue.Highstoplossprice {
				Logs.Println("扯损平仓空: ", v, heyue.Id, v.UnRealizedProfit, v.InitialMargin)
				Stoploss(user, heyue, v)
				return

			}

			return
		}

	}
	return
}
