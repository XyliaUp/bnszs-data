package game

import (
	"bnszs-data/models"
)

// Skilltargetfilter3 模型
type Skilltargetfilter3 struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	FireFilterTarget  []string `bns:"fire-filter-target;repeat:8;max:0" json:"fire-filter-target" xml:"fire-filter-target,attr"`
	ExecFilterTarget  []string `bns:"exec-filter-target;repeat:8;max:0" json:"exec-filter-target" xml:"exec-filter-target,attr"`
}

// 指定表名
func (Skilltargetfilter3) TableName() string {
	return "Skilltargetfilter3Data.xml"
}

// 指定版本
func (Skilltargetfilter3) TableVersion() string {
	return "0.3"
}

