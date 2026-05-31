package game

import (
	"bnszs-data/models"
)

// CombatPower 模型
type CombatPower struct {
	models.Record
	Id       int64 `bns:"id;key:true;required:true;min:1;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Version  int16 `bns:"version;required:true;min:-32768;max:32767" json:"version" xml:"version,attr"`
}

// 指定表名
func (CombatPower) TableName() string {
	return "CombatPowerData.xml"
}

// 指定版本
func (CombatPower) TableVersion() string {
	return "2.5"
}

