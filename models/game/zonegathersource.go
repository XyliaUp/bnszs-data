package game

import (
	"bnszs-data/models"
)

// Zonegathersource 模型
type Zonegathersource struct {
	models.Record
	Zone          int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id            int16 `bns:"id;key:true;required:true;min:-32768;max:127" json:"id" xml:"id,attr"`
	Alias         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Pos           models.Vector32 `bns:"pos;required:true;min:-2147483647" json:"pos" xml:"pos,attr"`
	GatherSource  string `bns:"gather-source;required:true;max:0" json:"gather-source" xml:"gather-source,attr"`
}

// 指定表名
func (Zonegathersource) TableName() string {
	return "ZonegathersourceData.xml"
}

// 指定版本
func (Zonegathersource) TableVersion() string {
	return "0.5"
}

