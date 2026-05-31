package game

import (
	"bnszs-data/models"
)

// BattleRoyalFieldEffectPouch 模型
type BattleRoyalFieldEffectPouch struct {
	models.Record
	Id      int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Effect  []string `bns:"effect;repeat:4;max:0" json:"effect" xml:"effect,attr"`
	Radius  models.Distance `bns:"radius;max:5000;default:16" json:"radius" xml:"radius,attr"`
}

// 指定表名
func (BattleRoyalFieldEffectPouch) TableName() string {
	return "BattleRoyalFieldEffectPouchData.xml"
}

// 指定版本
func (BattleRoyalFieldEffectPouch) TableVersion() string {
	return "0.7"
}

