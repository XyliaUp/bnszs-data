package game

import (
	"bnszs-data/models"
)

// MapGroup1Guide 模型
type MapGroup1Guide struct {
	models.Record
	MapGroup1        string `bns:"map-group-1;required:true;max:0" json:"map-group-1" xml:"map-group-1,attr"`
	ExpeditionDesc   string `bns:"expedition-desc;max:0" json:"expedition-desc" xml:"expedition-desc,attr"`
	ExpeditionImage  string `bns:"expedition-image;max:256" json:"expedition-image" xml:"expedition-image,attr"`
}

// 指定表名
func (MapGroup1Guide) TableName() string {
	return "MapGroup1GuideData.xml"
}

// 指定版本
func (MapGroup1Guide) TableVersion() string {
	return "0.1"
}

