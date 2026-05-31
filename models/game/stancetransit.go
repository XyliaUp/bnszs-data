package game

import (
	"bnszs-data/models"
)

// Stancetransit 模型
type Stancetransit struct {
	models.Record
	BeforeStance  models.StanceSeq `bns:"before-stance;key:true;required:true;max:0" json:"before-stance" xml:"before-stance,attr"`
	BeforeCombat  bool `bns:"before-combat;key:true;required:true;max:0" json:"before-combat" xml:"before-combat,attr"`
	AfterStance   models.StanceSeq `bns:"after-stance;key:true;required:true;max:0" json:"after-stance" xml:"after-stance,attr"`
	AfterCombat   bool `bns:"after-combat;key:true;required:true;max:0" json:"after-combat" xml:"after-combat,attr"`
	TransitAnim   string `bns:"transit-anim;max:60" json:"transit-anim" xml:"transit-anim,attr"`
}

// 指定表名
func (Stancetransit) TableName() string {
	return "StancetransitData.xml"
}

// 指定版本
func (Stancetransit) TableVersion() string {
	return "0.1"
}

