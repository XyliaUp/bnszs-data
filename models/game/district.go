package game

import (
	"bnszs-data/models"
)

// District 模型
type District struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2             string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	TalkToSelfQuests  []string `bns:"talk-to-self-quests;repeat:64;max:0" json:"talk-to-self-quests" xml:"talk-to-self-quests,attr"`
}

// 指定表名
func (District) TableName() string {
	return "DistrictData.xml"
}

// 指定版本
func (District) TableVersion() string {
	return "0.3"
}

