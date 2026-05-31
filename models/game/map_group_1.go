package game

import (
	"bnszs-data/models"
)

// MapGroup1 模型
type MapGroup1 struct {
	models.Record
	Id                 int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2              string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	MapGroup1Guide     string `bns:"map-group-1-guide;max:0" json:"map-group-1-guide" xml:"map-group-1-guide,attr"`
	TalkToSelfQuests   []string `bns:"talk-to-self-quests;repeat:127;max:0" json:"talk-to-self-quests" xml:"talk-to-self-quests,attr"`
	TalkToSelfQuests2  []string `bns:"talk-to-self-quests2;repeat:127;max:0" json:"talk-to-self-quests2" xml:"talk-to-self-quests2,attr"`
	TalkToSelfQuests3  []string `bns:"talk-to-self-quests3;repeat:127;max:0" json:"talk-to-self-quests3" xml:"talk-to-self-quests3,attr"`
}

// 指定表名
func (MapGroup1) TableName() string {
	return "MapGroup1Data.xml"
}

// 指定版本
func (MapGroup1) TableVersion() string {
	return "0.7"
}

