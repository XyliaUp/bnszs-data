package game

import (
	"bnszs-data/models"
)

// SkillCombo2 模型
type SkillCombo2 struct {
	models.Record
	Alias          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Group          SkillCombo2Group `bns:"group;required:true;max:0" json:"group" xml:"group,attr"`
	SortNo         int16 `bns:"sort-no;min:-32768;max:32767;default:0" json:"sort-no" xml:"sort-no,attr"`
	Name2          string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	ActionDesc     string `bns:"action-desc;max:0" json:"action-desc" xml:"action-desc,attr"`
	ComboDesc      string `bns:"combo-desc;max:0" json:"combo-desc" xml:"combo-desc,attr"`
	Video          string `bns:"video;max:70" json:"video" xml:"video,attr"`
	Skill          []int32 `bns:"skill;repeat:5;min:-2147483647;default:0" json:"skill" xml:"skill,attr"`
	SkillSlotType  SkillCombo2SkillSlotType `bns:"skill-slot-type;repeat:5;max:0;default:none" json:"skill-slot-type" xml:"skill-slot-type,attr"`
}

// 指定表名
func (SkillCombo2) TableName() string {
	return "SkillCombo2Data.xml"
}

// 指定版本
func (SkillCombo2) TableVersion() string {
	return "0.5"
}


// SkillCombo2Group 枚举类型定义
type SkillCombo2Group string

const (
	SkillCombo2Group_NONE SkillCombo2Group = "none"
	SkillCombo2Group_TARGET_DOWN SkillCombo2Group = "target-down"
	SkillCombo2Group_TARGET_STUN SkillCombo2Group = "target-stun"
	SkillCombo2Group_TARGET_KNEEL SkillCombo2Group = "target-kneel"
	SkillCombo2Group_TARGET_MIDAIR_1 SkillCombo2Group = "target-midair-1"
	SkillCombo2Group_TARGET_MIDAIR_2 SkillCombo2Group = "target-midair-2"
	SkillCombo2Group_TARGET_BACK SkillCombo2Group = "target-back"
	SkillCombo2Group_TARGET_HIT_CRITICAL SkillCombo2Group = "target-hit-critical"
	SkillCombo2Group_PLAYER_DOWN SkillCombo2Group = "player-down"
	SkillCombo2Group_PLAYER_SPRINT_JUMP SkillCombo2Group = "player-sprint-jump"
	SkillCombo2Group_PLAYER_GLIDING SkillCombo2Group = "player-gliding"
	SkillCombo2Group_PLAYER_DODGE SkillCombo2Group = "player-dodge"
	SkillCombo2Group_PLAYER_PARRY SkillCombo2Group = "player-parry"
	SkillCombo2Group_R_COMBO SkillCombo2Group = "r-combo"
	SkillCombo2Group_SUCCESS_SKILL_COUNTER SkillCombo2Group = "success-skill-counter"
	SkillCombo2Group_SUCCESS_SKILL_TRIPLEKICK SkillCombo2Group = "success-skill-triplekick"
	SkillCombo2Group_SUCCESS_SKILL_SLIDESTEP SkillCombo2Group = "success-skill-slidestep"
	SkillCombo2Group_SUCCESS_SKILL_RIGHT SkillCombo2Group = "success-skill-right"
	SkillCombo2Group_SUCCESS_SKILL_TAKEDOWN SkillCombo2Group = "success-skill-takedown"
)

func (t *SkillCombo2Group) UnmarshalText(text []byte) error {
	*t = SkillCombo2Group(string(text))
	return nil
}


// SkillCombo2SkillSlotType 枚举类型定义
type SkillCombo2SkillSlotType string

const (
	SkillCombo2SkillSlotType_NONE SkillCombo2SkillSlotType = "none"
	SkillCombo2SkillSlotType_SKILL_START SkillCombo2SkillSlotType = "skill-start"
	SkillCombo2SkillSlotType_COMBO SkillCombo2SkillSlotType = "combo"
)

func (t *SkillCombo2SkillSlotType) UnmarshalText(text []byte) error {
	*t = SkillCombo2SkillSlotType(string(text))
	return nil
}

