package game

import (
	"bnszs-data/models"
)

// AcquireRouteList 模型
type AcquireRouteList struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	AcquireRoute      []string `bns:"acquire-route;repeat:10;max:0" json:"acquire-route" xml:"acquire-route,attr"`
	AcquireRouteFull  []string `bns:"acquire-route-full;repeat:100;max:0" json:"acquire-route-full" xml:"acquire-route-full,attr"`
}

// 指定表名
func (AcquireRouteList) TableName() string {
	return "AcquireRouteListData.xml"
}

// 指定版本
func (AcquireRouteList) TableVersion() string {
	return "0.2"
}

