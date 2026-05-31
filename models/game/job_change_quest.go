package game

import (
	"bnszs-data/models"
)

// JobChangeQuest 模型
type JobChangeQuest struct {
	models.Record
	Job             models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	AcquireQuest    []int16 `bns:"acquire-quest;repeat:4;min:-32768;max:32767;default:0" json:"acquire-quest" xml:"acquire-quest,attr"`
	CompleteQuest   []int16 `bns:"complete-quest;repeat:16;min:-32768;max:32767;default:0" json:"complete-quest" xml:"complete-quest,attr"`
	ResetQuest      []int16 `bns:"reset-quest;repeat:4;min:-32768;max:32767;default:0" json:"reset-quest" xml:"reset-quest,attr"`
	ResetQuestFree  []int16 `bns:"reset-quest-free;repeat:16;min:-32768;max:32767;default:0" json:"reset-quest-free" xml:"reset-quest-free,attr"`
}

// 指定表名
func (JobChangeQuest) TableName() string {
	return "JobChangeQuestData.xml"
}

// 指定版本
func (JobChangeQuest) TableVersion() string {
	return "2.0"
}

