package game

import (
	"bnszs-data/models"
)

// NpcSealedDungeonReward 模型
type NpcSealedDungeonReward struct {
	models.Record
	Id                          int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	SealedLevel                 int8 `bns:"sealed-level;key:true;required:true;max:127" json:"sealed-level" xml:"sealed-level,attr"`
	Alias                       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RewardDefault               string `bns:"reward-default;max:0" json:"reward-default" xml:"reward-default,attr"`
	RewardEvent                 string `bns:"reward-event;max:0" json:"reward-event" xml:"reward-event,attr"`
	RewardPersonalDroppedPouch  string `bns:"reward-personal-dropped-pouch;max:0" json:"reward-personal-dropped-pouch" xml:"reward-personal-dropped-pouch,attr"`
}

// 指定表名
func (NpcSealedDungeonReward) TableName() string {
	return "NpcSealedDungeonRewardData.xml"
}

// 指定版本
func (NpcSealedDungeonReward) TableVersion() string {
	return "1.1"
}

