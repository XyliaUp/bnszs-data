package game

import (
	"bnszs-data/models"
)

// TreasureBoardReward 模型
type TreasureBoardReward struct {
	models.Record
	Id                    int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RewardGrade           int16 `bns:"reward-grade;required:true;min:1;max:10" json:"reward-grade" xml:"reward-grade,attr"`
	RewardItem            string `bns:"reward-item;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount       int16 `bns:"reward-item-count;min:1;max:9999;default:1" json:"reward-item-count" xml:"reward-item-count,attr"`
	MaxDrawCount          int16 `bns:"max-draw-count;min:1;max:1000;default:1" json:"max-draw-count" xml:"max-draw-count,attr"`
	RewardItemProbWeight  int32 `bns:"reward-item-prob-weight;min:1;max:10000000;default:1" json:"reward-item-prob-weight" xml:"reward-item-prob-weight,attr"`
}

// 指定表名
func (TreasureBoardReward) TableName() string {
	return "TreasureBoardRewardData.xml"
}

// 指定版本
func (TreasureBoardReward) TableVersion() string {
	return "0.3"
}

