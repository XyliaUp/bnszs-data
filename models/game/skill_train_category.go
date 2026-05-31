package game

import (
	"bnszs-data/models"
)

// SkillTrainCategory 模型
type SkillTrainCategory struct {
	models.Record
	Job                     models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	ViewSkillId             int32 `bns:"view-skill-id;key:true;required:true;min:-2147483647" json:"view-skill-id" xml:"view-skill-id,attr"`
	TreeId                  int32 `bns:"tree-id;min:1;max:200000000;default:1" json:"tree-id" xml:"tree-id,attr"`
	PcLevel                 int16 `bns:"pc-level;min:1;max:100;default:1" json:"pc-level" xml:"pc-level,attr"`
	PcMasteryLevel          int16 `bns:"pc-mastery-level;max:100;default:0" json:"pc-mastery-level" xml:"pc-mastery-level,attr"`
	CompleteQuest           string `bns:"complete-quest;max:0" json:"complete-quest" xml:"complete-quest,attr"`
	JumpingPcCompleteQuest  string `bns:"jumping-pc-complete-quest;max:0" json:"jumping-pc-complete-quest" xml:"jumping-pc-complete-quest,attr"`
	ConsumedTp              int32 `bns:"consumed-tp;min:-2147483647;default:0" json:"consumed-tp" xml:"consumed-tp,attr"`
	SortId                  int8 `bns:"sort-id;max:255;default:0" json:"sort-id" xml:"sort-id,attr"`
	UiInvisible             bool `bns:"ui-invisible;max:0;default:n" json:"ui-invisible" xml:"ui-invisible,attr"`
	ContextLockDisable      bool `bns:"context-lock-disable;max:0;default:n" json:"context-lock-disable" xml:"context-lock-disable,attr"`
}

// 指定表名
func (SkillTrainCategory) TableName() string {
	return "SkillTrainCategoryData.xml"
}

// 指定版本
func (SkillTrainCategory) TableVersion() string {
	return "1.0"
}

