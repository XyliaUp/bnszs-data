package game

import (
	"bnszs-data/models"
)

// Rankingpvestage 模型
type Rankingpvestage struct {
	models.Record
	Id                   int32 `bns:"id;key:true;required:true;min:1;max:30" json:"id" xml:"id,attr"`
	RankingNpcGradeText  []string `bns:"ranking-npc-grade-text;repeat:30;max:70" json:"ranking-npc-grade-text" xml:"ranking-npc-grade-text,attr"`
	UseRankingNpcGrade   bool `bns:"use-ranking-npc-grade;max:0;default:false" json:"use-ranking-npc-grade" xml:"use-ranking-npc-grade,attr"`
}

// 指定表名
func (Rankingpvestage) TableName() string {
	return "RankingpvestageData.xml"
}

// 指定版本
func (Rankingpvestage) TableVersion() string {
	return "1.1"
}

