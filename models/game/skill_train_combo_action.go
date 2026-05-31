package game

import (
	"bnszs-data/models"
)

// SkillTrainComboAction 模型
type SkillTrainComboAction struct {
	models.Record
	Alias                    string `bns:"alias;required:true;max:100" json:"alias" xml:"alias,attr"`
	Job                      models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	JobStyle                 SkillTrainComboActionJobStyle `bns:"job-style;key:true;required:true;max:0" json:"job-style" xml:"job-style,attr"`
	StanceIndex              int8 `bns:"stance-index;key:true;required:true;max:255" json:"stance-index" xml:"stance-index,attr"`
	BuffIndex                int8 `bns:"buff-index;key:true;required:true;max:255" json:"buff-index" xml:"buff-index,attr"`
	FunctionIndex            int8 `bns:"function-index;key:true;required:true;max:255" json:"function-index" xml:"function-index,attr"`
	StanceName               string `bns:"stance-name;max:0" json:"stance-name" xml:"stance-name,attr"`
	BuffName                 string `bns:"buff-name;max:0" json:"buff-name" xml:"buff-name,attr"`
	FunctionName             string `bns:"function-name;max:0" json:"function-name" xml:"function-name,attr"`
	FunctionDesc             string `bns:"function-desc;max:0" json:"function-desc" xml:"function-desc,attr"`
	ComboSkill               SkillTrainComboActionComboSkill `bns:"combo-skill;repeat:10;max:0;default:red" json:"combo-skill" xml:"combo-skill,attr"`
	SkillId                  []int32 `bns:"skill-id;repeat:10;min:-2147483647;default:0" json:"skill-id" xml:"skill-id,attr"`
	VariationId              []int8 `bns:"variation-id;repeat:10;min:-128;max:127;default:0" json:"variation-id" xml:"variation-id,attr"`
	ConditionIconNormalText  []string `bns:"condition-icon-normal-text;repeat:10;max:0" json:"condition-icon-normal-text" xml:"condition-icon-normal-text,attr"`
	ConditionIconOverText    []string `bns:"condition-icon-over-text;repeat:10;max:0" json:"condition-icon-over-text" xml:"condition-icon-over-text,attr"`
	ConditionTooltipText     []string `bns:"condition-tooltip-text;repeat:10;max:0" json:"condition-tooltip-text" xml:"condition-tooltip-text,attr"`
}

// 指定表名
func (SkillTrainComboAction) TableName() string {
	return "SkillTrainComboActionData.xml"
}

// 指定版本
func (SkillTrainComboAction) TableVersion() string {
	return "0.2"
}


// SkillTrainComboActionJobStyle 枚举类型定义
type SkillTrainComboActionJobStyle string

const (
	SkillTrainComboActionJobStyle_BASE_1 SkillTrainComboActionJobStyle = "base-1"
	SkillTrainComboActionJobStyle_BASE_2 SkillTrainComboActionJobStyle = "base-2"
	SkillTrainComboActionJobStyle_BASE_3 SkillTrainComboActionJobStyle = "base-3"
	SkillTrainComboActionJobStyle_BASE_4 SkillTrainComboActionJobStyle = "base-4"
	SkillTrainComboActionJobStyle_BASE_5 SkillTrainComboActionJobStyle = "base-5"
	SkillTrainComboActionJobStyle_ADVANCED_1 SkillTrainComboActionJobStyle = "advanced-1"
	SkillTrainComboActionJobStyle_ADVANCED_2 SkillTrainComboActionJobStyle = "advanced-2"
	SkillTrainComboActionJobStyle_ADVANCED_3 SkillTrainComboActionJobStyle = "advanced-3"
	SkillTrainComboActionJobStyle_ADVANCED_4 SkillTrainComboActionJobStyle = "advanced-4"
	SkillTrainComboActionJobStyle_ADVANCED_5 SkillTrainComboActionJobStyle = "advanced-5"
)

func (t *SkillTrainComboActionJobStyle) UnmarshalText(text []byte) error {
	*t = SkillTrainComboActionJobStyle(string(text))
	return nil
}


// SkillTrainComboActionComboSkill 枚举类型定义
type SkillTrainComboActionComboSkill string

const (
	SkillTrainComboActionComboSkill_RED SkillTrainComboActionComboSkill = "red"
	SkillTrainComboActionComboSkill_BLUE SkillTrainComboActionComboSkill = "blue"
	SkillTrainComboActionComboSkill_GREEN SkillTrainComboActionComboSkill = "green"
	SkillTrainComboActionComboSkill_YELLOW SkillTrainComboActionComboSkill = "yellow"
)

func (t *SkillTrainComboActionComboSkill) UnmarshalText(text []byte) error {
	*t = SkillTrainComboActionComboSkill(string(text))
	return nil
}

