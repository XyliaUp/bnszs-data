package game

import (
	"bnszs-data/models"
)

// HyperRacingGameReward 模型
type HyperRacingGameReward struct {
	models.Record
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RewardExp        int32 `bns:"reward-exp;default:0" json:"reward-exp" xml:"reward-exp,attr"`
	RewardMoney      int32 `bns:"reward-money;default:0" json:"reward-money" xml:"reward-money,attr"`
	RewardItem       []string `bns:"reward-item;repeat:4;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount  []int16 `bns:"reward-item-count;repeat:4;max:32767;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
}

// 指定表名
func (HyperRacingGameReward) TableName() string {
	return "HyperRacingGameRewardData.xml"
}

// 指定版本
func (HyperRacingGameReward) TableVersion() string {
	return "1.0"
}

