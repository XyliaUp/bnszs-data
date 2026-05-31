package game

import (
	"bnszs-data/models"
)

// SoulBoostMissionStep 模型
type SoulBoostMissionStep struct {
	models.Record
	Id                          int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Event                       string `bns:"event;max:0" json:"event" xml:"event,attr"`
	StepNumber                  int8 `bns:"step-number;min:1;max:40;default:0" json:"step-number" xml:"step-number,attr"`
	OpenConditionType           SoulBoostMissionStepOpenConditionType `bns:"open-condition-type;max:0;default:none" json:"open-condition-type" xml:"open-condition-type,attr"`
	OpenConditionValue          int16 `bns:"open-condition-value;min:-32768;max:32767;default:0" json:"open-condition-value" xml:"open-condition-value,attr"`
	ViewableType                SoulBoostMissionStepViewableType `bns:"viewable-type;max:0;default:none" json:"viewable-type" xml:"viewable-type,attr"`
	MissionTask                 []string `bns:"mission-task;repeat:50;max:0" json:"mission-task" xml:"mission-task,attr"`
	MissionStepRewardItem       []string `bns:"mission-step-reward-item;repeat:4;max:0" json:"mission-step-reward-item" xml:"mission-step-reward-item,attr"`
	MissionStepRewardItemCount  []int16 `bns:"mission-step-reward-item-count;repeat:4;min:-32768;max:32767;default:0" json:"mission-step-reward-item-count" xml:"mission-step-reward-item-count,attr"`
	Name                        string `bns:"name;max:16" json:"name" xml:"name,attr"`
	NameEn                      string `bns:"name-en;max:16" json:"name-en" xml:"name-en,attr"`
	NameFr                      string `bns:"name-fr;max:16" json:"name-fr" xml:"name-fr,attr"`
	NameDe                      string `bns:"name-de;max:16" json:"name-de" xml:"name-de,attr"`
	NamePt                      string `bns:"name-pt;max:16" json:"name-pt" xml:"name-pt,attr"`
	NameTh                      string `bns:"name-th;max:16" json:"name-th" xml:"name-th,attr"`
	NameVn                      string `bns:"name-vn;max:16" json:"name-vn" xml:"name-vn,attr"`
	NameText                    string `bns:"name-text;max:0" json:"name-text" xml:"name-text,attr"`
	Description                 string `bns:"description;max:128" json:"description" xml:"description,attr"`
	DescriptionEn               string `bns:"description-en;max:128" json:"description-en" xml:"description-en,attr"`
	DescriptionFr               string `bns:"description-fr;max:128" json:"description-fr" xml:"description-fr,attr"`
	DescriptionDe               string `bns:"description-de;max:128" json:"description-de" xml:"description-de,attr"`
	DescriptionPt               string `bns:"description-pt;max:128" json:"description-pt" xml:"description-pt,attr"`
	DescriptionTh               string `bns:"description-th;max:128" json:"description-th" xml:"description-th,attr"`
	DescriptionVn               string `bns:"description-vn;max:128" json:"description-vn" xml:"description-vn,attr"`
	DescriptionText             string `bns:"description-text;max:0" json:"description-text" xml:"description-text,attr"`
}

// 指定表名
func (SoulBoostMissionStep) TableName() string {
	return "SoulBoostMissionStepData.xml"
}

// 指定版本
func (SoulBoostMissionStep) TableVersion() string {
	return "8.1"
}


// SoulBoostMissionStepOpenConditionType 枚举类型定义
type SoulBoostMissionStepOpenConditionType string

const (
	SoulBoostMissionStepOpenConditionType_NONE SoulBoostMissionStepOpenConditionType = "none"
	SoulBoostMissionStepOpenConditionType_FREE SoulBoostMissionStepOpenConditionType = "free"
	SoulBoostMissionStepOpenConditionType_SEASON SoulBoostMissionStepOpenConditionType = "season"
	SoulBoostMissionStepOpenConditionType_PARTICIPATE_CHARACTER SoulBoostMissionStepOpenConditionType = "participate-character"
	SoulBoostMissionStepOpenConditionType_NEWBIE_EVENT SoulBoostMissionStepOpenConditionType = "newbie-event"
	SoulBoostMissionStepOpenConditionType_MISSION_TASK_COUNT SoulBoostMissionStepOpenConditionType = "mission-task-count"
	SoulBoostMissionStepOpenConditionType_CHARACTER_LEVEL SoulBoostMissionStepOpenConditionType = "character-level"
	SoulBoostMissionStepOpenConditionType_CHARACTER_MASTERY_LEVEL SoulBoostMissionStepOpenConditionType = "character-mastery-level"
)

func (t *SoulBoostMissionStepOpenConditionType) UnmarshalText(text []byte) error {
	*t = SoulBoostMissionStepOpenConditionType(string(text))
	return nil
}


// SoulBoostMissionStepViewableType 枚举类型定义
type SoulBoostMissionStepViewableType string

const (
	SoulBoostMissionStepViewableType_NONE SoulBoostMissionStepViewableType = "none"
	SoulBoostMissionStepViewableType_BEFORE_OPEN SoulBoostMissionStepViewableType = "before-open"
	SoulBoostMissionStepViewableType_AFTER_OPEN SoulBoostMissionStepViewableType = "after-open"
)

func (t *SoulBoostMissionStepViewableType) UnmarshalText(text []byte) error {
	*t = SoulBoostMissionStepViewableType(string(text))
	return nil
}

