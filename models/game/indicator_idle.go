package game

import (
	"bnszs-data/models"
)

// IndicatorIdle 模型
type IndicatorIdle struct {
	models.Record
	Alias       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MasterIdle  string `bns:"master-idle;max:0" json:"master-idle" xml:"master-idle,attr"`
	Npc         []string `bns:"npc;repeat:5;max:0" json:"npc" xml:"npc,attr"`
	Idle        []string `bns:"idle;repeat:5;max:0" json:"idle" xml:"idle,attr"`
}

// 指定表名
func (IndicatorIdle) TableName() string {
	return "IndicatorIdleData.xml"
}

// 指定版本
func (IndicatorIdle) TableVersion() string {
	return "0.1"
}

