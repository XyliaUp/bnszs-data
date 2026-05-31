package game

import (
	"bnszs-data/models"
)

// Zonebasecamp 模型
type Zonebasecamp struct {
	models.Record
	Zone    int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Id      int16 `bns:"id;key:true;required:true;min:-32768;max:127" json:"id" xml:"id,attr"`
	Alias   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Area    string `bns:"area;max:0" json:"area" xml:"area,attr"`
	Center  models.Vector32 `bns:"center;min:-2147483647;default:0,0,0" json:"center" xml:"center,attr"`
}

// 指定表名
func (Zonebasecamp) TableName() string {
	return "ZonebasecampData.xml"
}

// 指定版本
func (Zonebasecamp) TableVersion() string {
	return "0.5"
}

