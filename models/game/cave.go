package game

import (
	"bnszs-data/models"
)

// Cave 模型
type Cave struct {
	models.Record
	Id     int16 `bns:"id;key:true;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone   []string `bns:"zone;repeat:40;max:0" json:"zone" xml:"zone,attr"`
}

// 指定表名
func (Cave) TableName() string {
	return "CaveData.xml"
}

// 指定版本
func (Cave) TableVersion() string {
	return "0.4"
}

