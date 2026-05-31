package game

import (
	"bnszs-data/models"
)

// SealedDungeonReward 模型
type SealedDungeonReward struct {
	models.Record
	Id               int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Dungeon          string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
	SealedLevel      int8 `bns:"sealed-level;required:true;max:127" json:"sealed-level" xml:"sealed-level,attr"`
	RewardItem       []string `bns:"reward-item;repeat:5;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount  []int16 `bns:"reward-item-count;repeat:5;min:-32768;max:32767;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
}

// 指定表名
func (SealedDungeonReward) TableName() string {
	return "SealedDungeonRewardData.xml"
}

// 指定版本
func (SealedDungeonReward) TableVersion() string {
	return "1.2"
}

