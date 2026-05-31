package game

import (
	"bnszs-data/models"
)

// Zonepcspawn 模型
type Zonepcspawn struct {
	models.Record
	Zone         int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id           int16 `bns:"id;key:true;required:true;min:-32768;max:127" json:"id" xml:"id,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Pos          models.Vector32 `bns:"pos;required:true;min:-2147483647" json:"pos" xml:"pos,attr"`
	SummonPos    models.Vector32 `bns:"summon-pos;min:-2147483647;default:0,0,0" json:"summon-pos" xml:"summon-pos,attr"`
	Yaw          int16 `bns:"yaw;max:359;default:0" json:"yaw" xml:"yaw,attr"`
	Description  string `bns:"description;max:50" json:"description" xml:"description,attr"`
}

// 指定表名
func (Zonepcspawn) TableName() string {
	return "ZonepcspawnData.xml"
}

// 指定版本
func (Zonepcspawn) TableVersion() string {
	return "0.49"
}

