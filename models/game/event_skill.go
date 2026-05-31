package game

import (
	"bnszs-data/models"
)

// EventSkill 模型
type EventSkill struct {
	models.Record
	StanceType   models.StanceSeq `bns:"stance-type;key:true;required:true;max:0" json:"stance-type" xml:"stance-type,attr"`
	SkillResult  EventSkillSkillResult `bns:"skill-result;key:true;required:true;max:0" json:"skill-result" xml:"skill-result,attr"`
	EventType    EventSkillEventType `bns:"event-type;key:true;required:true;max:0" json:"event-type" xml:"event-type,attr"`
	State        EventSkillState `bns:"state;key:true;required:true;max:0" json:"state" xml:"state,attr"`
	Skill1       []int32 `bns:"skill-1;repeat:2;min:-2147483647;default:0" json:"skill-1" xml:"skill-1,attr"`
	Skill2       []int32 `bns:"skill-2;repeat:12;min:-2147483647;default:0" json:"skill-2" xml:"skill-2,attr"`
}

// 指定表名
func (EventSkill) TableName() string {
	return "EventSkillData.xml"
}

// 指定版本
func (EventSkill) TableVersion() string {
	return "0.6"
}


// EventSkillSkillResult 枚举类型定义
type EventSkillSkillResult string

const (
	EventSkillSkillResult_NONE EventSkillSkillResult = "none"
	EventSkillSkillResult_HIT EventSkillSkillResult = "hit"
	EventSkillSkillResult_MISS EventSkillSkillResult = "miss"
	EventSkillSkillResult_DODGE EventSkillSkillResult = "dodge"
	EventSkillSkillResult_PARRY EventSkillSkillResult = "parry"
	EventSkillSkillResult_PERFECT_PARRY EventSkillSkillResult = "perfect-parry"
	EventSkillSkillResult_BOUNCE EventSkillSkillResult = "bounce"
	EventSkillSkillResult_COUNTER EventSkillSkillResult = "counter"
	EventSkillSkillResult_CRITICAL_HIT EventSkillSkillResult = "critical-hit"
	EventSkillSkillResult_HIT_CRITICAL_HIT EventSkillSkillResult = "hit-critical-hit"
	EventSkillSkillResult_BACK_HIT_CRITICAL_HIT EventSkillSkillResult = "back-hit-critical-hit"
	EventSkillSkillResult_NOT_HIT EventSkillSkillResult = "not-hit"
	EventSkillSkillResult_ALL EventSkillSkillResult = "all"
	EventSkillSkillResult_HIT_CRITICAL_HIT_PARRY EventSkillSkillResult = "hit-critical-hit-parry"
	EventSkillSkillResult_PARRY_PERFECT_PARRY EventSkillSkillResult = "parry-perfect-parry"
	EventSkillSkillResult_FRONT_HIT_CRITICAL_HIT EventSkillSkillResult = "front-hit-critical-hit"
	EventSkillSkillResult_PARRY_PERFECT_PARRY_COUNTER EventSkillSkillResult = "parry-perfect-parry-counter"
	EventSkillSkillResult_PARRY_PERFECT_PARRY_DODGE EventSkillSkillResult = "parry-perfect-parry-dodge"
	EventSkillSkillResult_PARRY_DODGE EventSkillSkillResult = "parry-dodge"
)

func (t *EventSkillSkillResult) UnmarshalText(text []byte) error {
	*t = EventSkillSkillResult(string(text))
	return nil
}


// EventSkillEventType 枚举类型定义
type EventSkillEventType string

const (
	EventSkillEventType_NONE EventSkillEventType = "none"
	EventSkillEventType_ATTACK EventSkillEventType = "attack"
	EventSkillEventType_ATTACKED EventSkillEventType = "attacked"
)

func (t *EventSkillEventType) UnmarshalText(text []byte) error {
	*t = EventSkillEventType(string(text))
	return nil
}


// EventSkillState 枚举类型定义
type EventSkillState string

const (
	EventSkillState_NONE EventSkillState = "none"
	EventSkillState_HOLD_DEADBODY EventSkillState = "hold_deadbody"
)

func (t *EventSkillState) UnmarshalText(text []byte) error {
	*t = EventSkillState(string(text))
	return nil
}

