package game

import (
	"bnszs-data/models"
)

// Skilltooltipattribute 模型
type Skilltooltipattribute struct {
	models.Record
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ArgType          SkilltooltipattributeArgType `bns:"arg-type;repeat:4;max:0;default:none" json:"arg-type" xml:"arg-type,attr"`
	Text             string `bns:"text;max:0" json:"text" xml:"text,attr"`
	Icon             models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	SkillModifyType  SkilltooltipattributeSkillModifyType `bns:"skill-modify-type;max:0;default:none" json:"skill-modify-type" xml:"skill-modify-type,attr"`
}

// 指定表名
func (Skilltooltipattribute) TableName() string {
	return "SkilltooltipattributeData.xml"
}

// 指定版本
func (Skilltooltipattribute) TableVersion() string {
	return "0.10"
}


// SkilltooltipattributeArgType 枚举类型定义
type SkilltooltipattributeArgType string

const (
	SkilltooltipattributeArgType_NONE SkilltooltipattributeArgType = "none"
	SkilltooltipattributeArgType_DAMAGE_PERCENT_MIN_MAX SkilltooltipattributeArgType = "damage-percent-min-max"
	SkilltooltipattributeArgType_DAMAGE_PERCENT SkilltooltipattributeArgType = "damage-percent"
	SkilltooltipattributeArgType_TIME SkilltooltipattributeArgType = "time"
	SkilltooltipattributeArgType_STACK_COUNT SkilltooltipattributeArgType = "stack-count"
	SkilltooltipattributeArgType_EFFECT SkilltooltipattributeArgType = "effect"
	SkilltooltipattributeArgType_HEAL_PERCENT SkilltooltipattributeArgType = "heal-percent"
	SkilltooltipattributeArgType_DRAIN_PERCENT SkilltooltipattributeArgType = "drain-percent"
	SkilltooltipattributeArgType_SKILL SkilltooltipattributeArgType = "skill"
	SkilltooltipattributeArgType_CONSUME_PERCENT SkilltooltipattributeArgType = "consume-percent"
	SkilltooltipattributeArgType_PROBABILITY_PERCENT SkilltooltipattributeArgType = "probability-percent"
	SkilltooltipattributeArgType_STANCE_TYPE SkilltooltipattributeArgType = "stance-type"
	SkilltooltipattributeArgType_PERCENT SkilltooltipattributeArgType = "percent"
	SkilltooltipattributeArgType_COUNTER SkilltooltipattributeArgType = "counter"
	SkilltooltipattributeArgType_DISTANCE SkilltooltipattributeArgType = "distance"
	SkilltooltipattributeArgType_KEY_COMMAND SkilltooltipattributeArgType = "key-command"
	SkilltooltipattributeArgType_NUMBER SkilltooltipattributeArgType = "number"
	SkilltooltipattributeArgType_TEXT_ALIAS SkilltooltipattributeArgType = "text-alias"
	SkilltooltipattributeArgType_R_HYPERMOVE SkilltooltipattributeArgType = "r-hypermove"
	SkilltooltipattributeArgType_R_HEAL_PERCENT SkilltooltipattributeArgType = "r-heal-percent"
	SkilltooltipattributeArgType_R_HEAL_DIFF SkilltooltipattributeArgType = "r-heal-diff"
	SkilltooltipattributeArgType_R_SHIELD_PERCENT SkilltooltipattributeArgType = "r-shield-percent"
	SkilltooltipattributeArgType_R_SHIELD_DIFF SkilltooltipattributeArgType = "r-shield-diff"
	SkilltooltipattributeArgType_R_SUPPORT_PERCENT SkilltooltipattributeArgType = "r-support-percent"
	SkilltooltipattributeArgType_R_SUPPORT_DIFF SkilltooltipattributeArgType = "r-support-diff"
)

func (t *SkilltooltipattributeArgType) UnmarshalText(text []byte) error {
	*t = SkilltooltipattributeArgType(string(text))
	return nil
}


// SkilltooltipattributeSkillModifyType 枚举类型定义
type SkilltooltipattributeSkillModifyType string

const (
	SkilltooltipattributeSkillModifyType_NONE SkilltooltipattributeSkillModifyType = "none"
	SkilltooltipattributeSkillModifyType_RECYCLE_DURATION SkilltooltipattributeSkillModifyType = "recycle-duration"
	SkilltooltipattributeSkillModifyType_SP_CONSUME SkilltooltipattributeSkillModifyType = "sp-consume"
	SkilltooltipattributeSkillModifyType_DAMAGE SkilltooltipattributeSkillModifyType = "damage"
	SkilltooltipattributeSkillModifyType_HP_DRAIN SkilltooltipattributeSkillModifyType = "hp-drain"
	SkilltooltipattributeSkillModifyType_HEAL_PERCENT SkilltooltipattributeSkillModifyType = "heal-percent"
)

func (t *SkilltooltipattributeSkillModifyType) UnmarshalText(text []byte) error {
	*t = SkilltooltipattributeSkillModifyType(string(text))
	return nil
}

