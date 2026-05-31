package game

import (
	"bnszs-data/models"
)

// FeedbackBossNpc 模型
type FeedbackBossNpc struct {
	models.Record
	Alias       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Npc         string `bns:"npc;required:true;max:0" json:"npc" xml:"npc,attr"`
	SkillScore  []string `bns:"skill-score;repeat:8;max:0" json:"skill-score" xml:"skill-score,attr"`
}

// 指定表名
func (FeedbackBossNpc) TableName() string {
	return "FeedbackBossNpcData.xml"
}

// 指定版本
func (FeedbackBossNpc) TableVersion() string {
	return "1.2"
}

