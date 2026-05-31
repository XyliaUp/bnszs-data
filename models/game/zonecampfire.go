package game

import (
	"bnszs-data/models"
)

// Zonecampfire 模型
type Zonecampfire struct {
	models.Record
	Zone      int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id        int16 `bns:"id;key:true;required:true;min:-32768;max:20" json:"id" xml:"id,attr"`
	Alias     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Campfire  string `bns:"campfire;required:true;max:0" json:"campfire" xml:"campfire,attr"`
	Position  models.Vector32 `bns:"position;required:true;min:-2147483647" json:"position" xml:"position,attr"`
}

// 指定表名
func (Zonecampfire) TableName() string {
	return "ZonecampfireData.xml"
}

// 指定版本
func (Zonecampfire) TableVersion() string {
	return "0.3"
}

