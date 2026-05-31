package game

import (
	"bnszs-data/models"
)

// QuestSealedDungeonReward 模型
type QuestSealedDungeonReward struct {
	models.Record
	Id              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	SealedLevel     int8 `bns:"sealed-level;key:true;required:true;max:127" json:"sealed-level" xml:"sealed-level,attr"`
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	FixedItem       []string `bns:"fixed-item;repeat:4;max:0" json:"fixed-item" xml:"fixed-item,attr"`
	FixedItemCount  []int16 `bns:"fixed-item-count;repeat:4;min:-32768;max:32767;default:0" json:"fixed-item-count" xml:"fixed-item-count,attr"`
}

// 指定表名
func (QuestSealedDungeonReward) TableName() string {
	return "QuestSealedDungeonRewardData.xml"
}

// 指定版本
func (QuestSealedDungeonReward) TableVersion() string {
	return "1.0"
}

