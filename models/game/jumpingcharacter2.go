package game

import (
	"bnszs-data/models"
)

// Jumpingcharacter2 模型
type Jumpingcharacter2 struct {
	models.Record
	RequiredLevel               int16 `bns:"required-level;required:true;max:32767" json:"required-level" xml:"required-level,attr"`
	RequiredPrecedingEpicQuest  string `bns:"required-preceding-epic-quest;required:true;max:0" json:"required-preceding-epic-quest" xml:"required-preceding-epic-quest,attr"`
	LastEpicQuestToComplete     string `bns:"last-epic-quest-to-complete;required:true;max:0" json:"last-epic-quest-to-complete" xml:"last-epic-quest-to-complete,attr"`
	QuestToComplete             []string `bns:"quest-to-complete;repeat:20;max:0" json:"quest-to-complete" xml:"quest-to-complete,attr"`
	WarpToPcspawn               string `bns:"warp-to-pcspawn;max:0" json:"warp-to-pcspawn" xml:"warp-to-pcspawn,attr"`
	Faction1Item                string `bns:"faction1-item;max:0" json:"faction1-item" xml:"faction1-item,attr"`
	Faction2Item                string `bns:"faction2-item;max:0" json:"faction2-item" xml:"faction2-item,attr"`
	RewardExp                   int32 `bns:"reward-exp;min:-2147483647;default:0" json:"reward-exp" xml:"reward-exp,attr"`
	RewardMoney                 int32 `bns:"reward-money;min:-2147483647;default:0" json:"reward-money" xml:"reward-money,attr"`
	RewardItem                  []string `bns:"reward-item;repeat:4;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount             []int16 `bns:"reward-item-count;repeat:4;min:-32768;max:32767;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
}

// 指定表名
func (Jumpingcharacter2) TableName() string {
	return "Jumpingcharacter2Data.xml"
}

// 指定版本
func (Jumpingcharacter2) TableVersion() string {
	return "0.1"
}

