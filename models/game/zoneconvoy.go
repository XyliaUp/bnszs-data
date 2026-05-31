package game

import (
	"bnszs-data/models"
)

// Zoneconvoy 模型
type Zoneconvoy struct {
	models.Record
	Zone   int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id     int16 `bns:"id;key:true;required:true;min:-32768;max:127" json:"id" xml:"id,attr"`
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
}

// 指定表名
func (Zoneconvoy) TableName() string {
	return "ZoneconvoyData.xml"
}

// 指定版本
func (Zoneconvoy) TableVersion() string {
	return "0.6"
}

