package game

import (
	"bnszs-data/models"
)

// BattleRoyalFieldItemSpawnPosition 模型
type BattleRoyalFieldItemSpawnPosition struct {
	models.Record
	Id     int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
}

// 指定表名
func (BattleRoyalFieldItemSpawnPosition) TableName() string {
	return "BattleRoyalFieldItemSpawnPositionData.xml"
}

// 指定版本
func (BattleRoyalFieldItemSpawnPosition) TableVersion() string {
	return "0.2"
}

