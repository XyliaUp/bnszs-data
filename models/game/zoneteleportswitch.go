package game

import (
	"bnszs-data/models"
)

// Zoneteleportswitch 模型
type Zoneteleportswitch struct {
	models.Record
	Zone              int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id                int16 `bns:"id;key:true;required:true;min:-32768;max:127" json:"id" xml:"id,attr"`
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Position          models.Vector32 `bns:"position;required:true;min:-2147483647" json:"position" xml:"position,attr"`
	ActivateRadius    models.Distance `bns:"activate-radius;required:true;min:-32768;max:32767" json:"activate-radius" xml:"activate-radius,attr"`
	ActivateTeleport  string `bns:"activate-teleport;required:true;max:0" json:"activate-teleport" xml:"activate-teleport,attr"`
}

// 指定表名
func (Zoneteleportswitch) TableName() string {
	return "ZoneteleportswitchData.xml"
}

// 指定版本
func (Zoneteleportswitch) TableVersion() string {
	return "0.6"
}

