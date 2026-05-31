package game

import (
	"bnszs-data/models"
)

// Slatescrollstone 模型
type Slatescrollstone struct {
	models.Record
	Scroll   string `bns:"scroll;required:true;max:0;default:null" json:"scroll" xml:"scroll,attr"`
	Stone    string `bns:"stone;required:true;max:0;default:null" json:"stone" xml:"stone,attr"`
	Tooltip  bool `bns:"tooltip;max:0;default:n" json:"tooltip" xml:"tooltip,attr"`
}

// 指定表名
func (Slatescrollstone) TableName() string {
	return "SlatescrollstoneData.xml"
}

// 指定版本
func (Slatescrollstone) TableVersion() string {
	return "0.1"
}

