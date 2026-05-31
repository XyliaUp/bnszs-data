package game

import (
	"bnszs-data/models"
)

// Zoneteleportposition 模型
type Zoneteleportposition struct {
	models.Record
	Alias     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone      int32 `bns:"zone;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Position  models.Vector32 `bns:"position;required:true;min:-2147483647" json:"position" xml:"position,attr"`
	Yaw       int16 `bns:"yaw;max:359;default:0" json:"yaw" xml:"yaw,attr"`
}

// 指定表名
func (Zoneteleportposition) TableName() string {
	return "ZoneteleportpositionData.xml"
}

// 指定版本
func (Zoneteleportposition) TableVersion() string {
	return "0.2"
}

