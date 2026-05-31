package game

import (
	"bnszs-data/models"
)

// Pcinitialsetting 模型
type Pcinitialsetting struct {
	models.Record
	Race              models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Job               models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Level             int16 `bns:"level;key:true;required:true;min:1;max:100" json:"level" xml:"level,attr"`
	Quest             []string `bns:"quest;repeat:2;max:0" json:"quest" xml:"quest,attr"`
	QuestMissionStep  []int8 `bns:"quest-mission-step;repeat:2;min:-128;max:127;default:1" json:"quest-mission-step" xml:"quest-mission-step,attr"`
	IsJumpingQuest    bool `bns:"is-jumping-quest;max:0;default:y" json:"is-jumping-quest" xml:"is-jumping-quest,attr"`
}

// 指定表名
func (Pcinitialsetting) TableName() string {
	return "PcinitialsettingData.xml"
}

// 指定版本
func (Pcinitialsetting) TableVersion() string {
	return "3.0"
}

