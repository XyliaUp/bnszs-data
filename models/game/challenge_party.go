package game

import (
	"bnszs-data/models"
)

// ChallengeParty 模型
type ChallengeParty struct {
	models.Record
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone               string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Name2              string `bns:"name2;required:true;max:0" json:"name2" xml:"name2,attr"`
	ArenaMinimap       string `bns:"arena-minimap;max:70" json:"arena-minimap" xml:"arena-minimap,attr"`
	RequiredItem       []string `bns:"required-item;repeat:2;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount  []int16 `bns:"required-item-count;repeat:2;max:1000;default:1" json:"required-item-count" xml:"required-item-count,attr"`
	UseTrainingMode    bool `bns:"use-training-mode;max:0;default:n" json:"use-training-mode" xml:"use-training-mode,attr"`
	Group              string `bns:"group;max:0" json:"group" xml:"group,attr"`
	PlayTime           string `bns:"play-time;max:3600000;default:0" json:"play-time" xml:"play-time,attr"`
	PatternTime        []string `bns:"pattern-time;repeat:8;max:600000;default:0" json:"pattern-time" xml:"pattern-time,attr"`
	ScorePerEvaluate   int32 `bns:"score-per-evaluate;default:100000" json:"score-per-evaluate" xml:"score-per-evaluate,attr"`
	KillScore          int32 `bns:"kill-score;max:99999;default:0" json:"kill-score" xml:"kill-score,attr"`
}

// 指定表名
func (ChallengeParty) TableName() string {
	return "ChallengePartyData.xml"
}

// 指定版本
func (ChallengeParty) TableVersion() string {
	return "0.14"
}

