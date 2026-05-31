package game

import (
	"bnszs-data/models"
)

// MapArea 模型
type MapArea struct {
	models.Record
	Id     int16 `bns:"id;key:true;required:true;min:1;max:10000" json:"id" xml:"id,attr"`
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2  string `bns:"name2;required:true;max:0" json:"name2" xml:"name2,attr"`
}

// 指定表名
func (MapArea) TableName() string {
	return "MapAreaData.xml"
}

// 指定版本
func (MapArea) TableVersion() string {
	return "0.2"
}

