package game

import (
	"bnszs-data/models"
)

// Zonerespawn 模型
type Zonerespawn struct {
	models.Record
	Zone              int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id                int16 `bns:"id;key:true;required:true;min:-32768;max:127" json:"id" xml:"id,attr"`
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Area              string `bns:"area;max:0" json:"area" xml:"area,attr"`
	Center            models.Vector32 `bns:"center;min:-2147483647" json:"center" xml:"center,attr"`
	ActivatedFaction  []string `bns:"activated-faction;repeat:4;max:0" json:"activated-faction" xml:"activated-faction,attr"`
}

// 指定表名
func (Zonerespawn) TableName() string {
	return "ZonerespawnData.xml"
}

// 指定版本
func (Zonerespawn) TableVersion() string {
	return "0.46"
}

