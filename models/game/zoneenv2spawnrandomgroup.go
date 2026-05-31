package game

import (
	"bnszs-data/models"
)

// Zoneenv2spawnrandomgroup 模型
type Zoneenv2spawnrandomgroup struct {
	models.Record
	Zone     int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	GroupId  int16 `bns:"group-id;key:true;required:true;min:1;max:32767" json:"group-id" xml:"group-id,attr"`
	Alias    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
}

// 指定表名
func (Zoneenv2spawnrandomgroup) TableName() string {
	return "Zoneenv2spawnrandomgroupData.xml"
}

// 指定版本
func (Zoneenv2spawnrandomgroup) TableVersion() string {
	return "0.2"
}

