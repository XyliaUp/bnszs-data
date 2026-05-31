package game

import (
	"bnszs-data/models"
)

// GmSpawnNpc 模型
type GmSpawnNpc struct {
	models.Record
	Id     int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Npc    string `bns:"npc;required:true;max:0" json:"npc" xml:"npc,attr"`
}

// 指定表名
func (GmSpawnNpc) TableName() string {
	return "GmSpawnNpcData.xml"
}

// 指定版本
func (GmSpawnNpc) TableVersion() string {
	return "1.0"
}

