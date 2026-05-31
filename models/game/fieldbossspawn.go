package game

import (
	"bnszs-data/models"
)

// Fieldbossspawn 模型
type Fieldbossspawn struct {
	models.Record
	Id                 int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Npc                string `bns:"npc;required:true;max:0" json:"npc" xml:"npc,attr"`
	SpawnAlarmMessage  string `bns:"spawn-alarm-message;max:0" json:"spawn-alarm-message" xml:"spawn-alarm-message,attr"`
}

// 指定表名
func (Fieldbossspawn) TableName() string {
	return "FieldbossspawnData.xml"
}

// 指定版本
func (Fieldbossspawn) TableVersion() string {
	return "0.6"
}

