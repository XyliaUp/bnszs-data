package game

import (
	"bnszs-data/models"
)

// SkillTrainingRoomGroup 模型
type SkillTrainingRoomGroup struct {
	models.Record
	Id                         int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	GroupName                  string `bns:"group-name;max:0" json:"group-name" xml:"group-name,attr"`
	GroupDesc                  string `bns:"group-desc;max:0" json:"group-desc" xml:"group-desc,attr"`
	Job                        models.JobSeq `bns:"job;max:10;default:job-none" json:"job" xml:"job,attr"`
	HasReward                  bool `bns:"has-reward;max:0;default:n" json:"has-reward" xml:"has-reward,attr"`
	GroupRequiredLevel         int8 `bns:"group-required-level;max:100;default:0" json:"group-required-level" xml:"group-required-level,attr"`
	GroupRequiredMasteryLevel  int8 `bns:"group-required-mastery-level;max:100;default:0" json:"group-required-mastery-level" xml:"group-required-mastery-level,attr"`
	GroupLevelText             string `bns:"group-level-text;max:0" json:"group-level-text" xml:"group-level-text,attr"`
	SubjectId                  []string `bns:"subject-id;repeat:8;max:0;default:0" json:"subject-id" xml:"subject-id,attr"`
	JobStyle                   SkillTrainingRoomGroupJobStyle `bns:"job-style;max:0;default:base-1" json:"job-style" xml:"job-style,attr"`
	SortNumber                 int16 `bns:"sort-number;min:-32768;max:32767;default:0" json:"sort-number" xml:"sort-number,attr"`
	Achievement                string `bns:"achievement;max:0" json:"achievement" xml:"achievement,attr"`
}

// 指定表名
func (SkillTrainingRoomGroup) TableName() string {
	return "SkillTrainingRoomGroupData.xml"
}

// 指定版本
func (SkillTrainingRoomGroup) TableVersion() string {
	return "0.12"
}


// SkillTrainingRoomGroupJobStyle 枚举类型定义
type SkillTrainingRoomGroupJobStyle string

const (
	SkillTrainingRoomGroupJobStyle_BASE_1 SkillTrainingRoomGroupJobStyle = "base-1"
	SkillTrainingRoomGroupJobStyle_BASE_2 SkillTrainingRoomGroupJobStyle = "base-2"
	SkillTrainingRoomGroupJobStyle_BASE_3 SkillTrainingRoomGroupJobStyle = "base-3"
	SkillTrainingRoomGroupJobStyle_BASE_4 SkillTrainingRoomGroupJobStyle = "base-4"
	SkillTrainingRoomGroupJobStyle_BASE_5 SkillTrainingRoomGroupJobStyle = "base-5"
	SkillTrainingRoomGroupJobStyle_ADVANCED_1 SkillTrainingRoomGroupJobStyle = "advanced-1"
	SkillTrainingRoomGroupJobStyle_ADVANCED_2 SkillTrainingRoomGroupJobStyle = "advanced-2"
	SkillTrainingRoomGroupJobStyle_ADVANCED_3 SkillTrainingRoomGroupJobStyle = "advanced-3"
	SkillTrainingRoomGroupJobStyle_ADVANCED_4 SkillTrainingRoomGroupJobStyle = "advanced-4"
	SkillTrainingRoomGroupJobStyle_ADVANCED_5 SkillTrainingRoomGroupJobStyle = "advanced-5"
)

func (t *SkillTrainingRoomGroupJobStyle) UnmarshalText(text []byte) error {
	*t = SkillTrainingRoomGroupJobStyle(string(text))
	return nil
}

