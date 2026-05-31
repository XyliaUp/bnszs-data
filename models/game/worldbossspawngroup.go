package game

import (
	"bnszs-data/models"
)

// Worldbossspawngroup 模型
type Worldbossspawngroup struct {
	models.Record
	Id     int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
}

// 指定表名
func (Worldbossspawngroup) TableName() string {
	return "WorldbossspawngroupData.xml"
}

// 指定版本
func (Worldbossspawngroup) TableVersion() string {
	return "1.0"
}

