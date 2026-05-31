package game

import (
	"bnszs-data/models"
)

// SoulBoostMissionTask 模型
type SoulBoostMissionTask struct {
	models.Record
	Id                         int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                       string `bns:"name;max:128" json:"name" xml:"name,attr"`
	NameEn                     string `bns:"name-en;max:128" json:"name-en" xml:"name-en,attr"`
	NameFr                     string `bns:"name-fr;max:128" json:"name-fr" xml:"name-fr,attr"`
	NameDe                     string `bns:"name-de;max:128" json:"name-de" xml:"name-de,attr"`
	NamePt                     string `bns:"name-pt;max:128" json:"name-pt" xml:"name-pt,attr"`
	NameTh                     string `bns:"name-th;max:128" json:"name-th" xml:"name-th,attr"`
	NameVn                     string `bns:"name-vn;max:128" json:"name-vn" xml:"name-vn,attr"`
	NameText                   string `bns:"name-text;max:0" json:"name-text" xml:"name-text,attr"`
	Event                      string `bns:"event;max:0" json:"event" xml:"event,attr"`
	MissionStep                string `bns:"mission-step;max:0" json:"mission-step" xml:"mission-step,attr"`
	TaskNumber                 int8 `bns:"task-number;min:1;max:50" json:"task-number" xml:"task-number,attr"`
	Mission                    string `bns:"mission;max:0" json:"mission" xml:"mission,attr"`
	ProceedableType            SoulBoostMissionTaskProceedableType `bns:"proceedable-type;max:0;default:none" json:"proceedable-type" xml:"proceedable-type,attr"`
	ActorType                  SoulBoostMissionTaskActorType `bns:"actor-type;max:0;default:none" json:"actor-type" xml:"actor-type,attr"`
	GoalCount                  int64 `bns:"goal-count;min:-9223372036854775807;max:9223372036854775807;default:0" json:"goal-count" xml:"goal-count,attr"`
	MissionTaskRepeatType      SoulBoostMissionTaskMissionTaskRepeatType `bns:"mission-task-repeat-type;max:0;default:none" json:"mission-task-repeat-type" xml:"mission-task-repeat-type,attr"`
	MissionTaskRepeatMaxCount  int64 `bns:"mission-task-repeat-max-count;min:-9223372036854775807;max:9223372036854775807;default:0" json:"mission-task-repeat-max-count" xml:"mission-task-repeat-max-count,attr"`
	MissionPoint               int32 `bns:"mission-point;max:10000000" json:"mission-point" xml:"mission-point,attr"`
	MissionLevel               int8 `bns:"mission-level;min:1;max:8;default:1" json:"mission-level" xml:"mission-level,attr"`
	Description                string `bns:"description;max:128" json:"description" xml:"description,attr"`
	DescriptionEn              string `bns:"description-en;max:128" json:"description-en" xml:"description-en,attr"`
	DescriptionFr              string `bns:"description-fr;max:128" json:"description-fr" xml:"description-fr,attr"`
	DescriptionDe              string `bns:"description-de;max:128" json:"description-de" xml:"description-de,attr"`
	DescriptionPt              string `bns:"description-pt;max:128" json:"description-pt" xml:"description-pt,attr"`
	DescriptionTh              string `bns:"description-th;max:128" json:"description-th" xml:"description-th,attr"`
	DescriptionVn              string `bns:"description-vn;max:128" json:"description-vn" xml:"description-vn,attr"`
	DescriptionText            string `bns:"description-text;max:0" json:"description-text" xml:"description-text,attr"`
}

// 指定表名
func (SoulBoostMissionTask) TableName() string {
	return "SoulBoostMissionTaskData.xml"
}

// 指定版本
func (SoulBoostMissionTask) TableVersion() string {
	return "8.0"
}


// SoulBoostMissionTaskProceedableType 枚举类型定义
type SoulBoostMissionTaskProceedableType string

const (
	SoulBoostMissionTaskProceedableType_NONE SoulBoostMissionTaskProceedableType = "none"
	SoulBoostMissionTaskProceedableType_BEFORE_OPEN SoulBoostMissionTaskProceedableType = "before-open"
	SoulBoostMissionTaskProceedableType_AFTER_OPEN SoulBoostMissionTaskProceedableType = "after-open"
)

func (t *SoulBoostMissionTaskProceedableType) UnmarshalText(text []byte) error {
	*t = SoulBoostMissionTaskProceedableType(string(text))
	return nil
}


// SoulBoostMissionTaskActorType 枚举类型定义
type SoulBoostMissionTaskActorType string

const (
	SoulBoostMissionTaskActorType_NONE SoulBoostMissionTaskActorType = "none"
	SoulBoostMissionTaskActorType_CHARACTER SoulBoostMissionTaskActorType = "character"
	SoulBoostMissionTaskActorType_ACCOUNT SoulBoostMissionTaskActorType = "account"
)

func (t *SoulBoostMissionTaskActorType) UnmarshalText(text []byte) error {
	*t = SoulBoostMissionTaskActorType(string(text))
	return nil
}


// SoulBoostMissionTaskMissionTaskRepeatType 枚举类型定义
type SoulBoostMissionTaskMissionTaskRepeatType string

const (
	SoulBoostMissionTaskMissionTaskRepeatType_NONE SoulBoostMissionTaskMissionTaskRepeatType = "none"
	SoulBoostMissionTaskMissionTaskRepeatType_DAILY SoulBoostMissionTaskMissionTaskRepeatType = "daily"
	SoulBoostMissionTaskMissionTaskRepeatType_WEEKLY SoulBoostMissionTaskMissionTaskRepeatType = "weekly"
)

func (t *SoulBoostMissionTaskMissionTaskRepeatType) UnmarshalText(text []byte) error {
	*t = SoulBoostMissionTaskMissionTaskRepeatType(string(text))
	return nil
}

