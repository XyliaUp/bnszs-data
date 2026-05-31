package game

import (
	"bnszs-data/models"
)

// SkillTrait 模型
type SkillTrait struct {
	models.Record
	Alias                                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Job                                        models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	JobStyle                                   SkillTraitJobStyle `bns:"job-style;key:true;required:true;max:0" json:"job-style" xml:"job-style,attr"`
	Tier                                       int8 `bns:"tier;key:true;required:true;max:5" json:"tier" xml:"tier,attr"`
	TierVariation                              int8 `bns:"tier-variation;key:true;required:true;min:1;max:3" json:"tier-variation" xml:"tier-variation,attr"`
	Enable                                     bool `bns:"enable;max:0;default:y" json:"enable" xml:"enable,attr"`
	FixedSkill3Id                              []int32 `bns:"fixed-skill3-id;repeat:64;min:-2147483647;default:0" json:"fixed-skill3-id" xml:"fixed-skill3-id,attr"`
	VariableSkill3Id                           []int32 `bns:"variable-skill3-id;repeat:32;min:-2147483647;default:0" json:"variable-skill3-id" xml:"variable-skill3-id,attr"`
	VariableSkill3VariationId                  []int8 `bns:"variable-skill3-variation-id;repeat:32;max:64;default:0" json:"variable-skill3-variation-id" xml:"variable-skill3-variation-id,attr"`
	Name2                                      string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	IconTexture                                string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex                                  int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	TraitSymbol                                string `bns:"trait-symbol;max:0" json:"trait-symbol" xml:"trait-symbol,attr"`
	TraitSymbolIndex                           int16 `bns:"trait-symbol-index;min:-32768;max:32767;default:0" json:"trait-symbol-index" xml:"trait-symbol-index,attr"`
	TooltipTrainName                           string `bns:"tooltip-train-name;max:0" json:"tooltip-train-name" xml:"tooltip-train-name,attr"`
	TooltipTrainDescription                    string `bns:"tooltip-train-description;max:0" json:"tooltip-train-description" xml:"tooltip-train-description,attr"`
	TooltipEffectDescription                   string `bns:"tooltip-effect-description;max:0" json:"tooltip-effect-description" xml:"tooltip-effect-description,attr"`
	TooltipSkillSystematizationGroup           []string `bns:"tooltip-skill-systematization-group;repeat:6;max:0" json:"tooltip-skill-systematization-group" xml:"tooltip-skill-systematization-group,attr"`
	TooltipAcquireSkillListSkill3Id            []int32 `bns:"tooltip-acquire-skill-list-skill3-id;repeat:6;min:-2147483647;default:0" json:"tooltip-acquire-skill-list-skill3-id" xml:"tooltip-acquire-skill-list-skill3-id,attr"`
	TooltipAcquireSkillListSkill3Description   []string `bns:"tooltip-acquire-skill-list-skill3-description;repeat:6;max:0" json:"tooltip-acquire-skill-list-skill3-description" xml:"tooltip-acquire-skill-list-skill3-description,attr"`
	TooltipVariableSkillListSkill3Id           []int32 `bns:"tooltip-variable-skill-list-skill3-id;repeat:6;min:-2147483647;default:0" json:"tooltip-variable-skill-list-skill3-id" xml:"tooltip-variable-skill-list-skill3-id,attr"`
	TooltipVariableSkillListSkill3VariationId  []int8 `bns:"tooltip-variable-skill-list-skill3-variation-id;repeat:6;max:64;default:0" json:"tooltip-variable-skill-list-skill3-variation-id" xml:"tooltip-variable-skill-list-skill3-variation-id,attr"`
	TooltipVariableSkillListSkill3Description  []string `bns:"tooltip-variable-skill-list-skill3-description;repeat:6;max:0" json:"tooltip-variable-skill-list-skill3-description" xml:"tooltip-variable-skill-list-skill3-description,attr"`
}

// 指定表名
func (SkillTrait) TableName() string {
	return "SkillTraitData.xml"
}

// 指定版本
func (SkillTrait) TableVersion() string {
	return "0.11"
}


// SkillTraitJobStyle 枚举类型定义
type SkillTraitJobStyle string

const (
	SkillTraitJobStyle_BASE_1 SkillTraitJobStyle = "base-1"
	SkillTraitJobStyle_BASE_2 SkillTraitJobStyle = "base-2"
	SkillTraitJobStyle_BASE_3 SkillTraitJobStyle = "base-3"
	SkillTraitJobStyle_BASE_4 SkillTraitJobStyle = "base-4"
	SkillTraitJobStyle_BASE_5 SkillTraitJobStyle = "base-5"
	SkillTraitJobStyle_ADVANCED_1 SkillTraitJobStyle = "advanced-1"
	SkillTraitJobStyle_ADVANCED_2 SkillTraitJobStyle = "advanced-2"
	SkillTraitJobStyle_ADVANCED_3 SkillTraitJobStyle = "advanced-3"
	SkillTraitJobStyle_ADVANCED_4 SkillTraitJobStyle = "advanced-4"
	SkillTraitJobStyle_ADVANCED_5 SkillTraitJobStyle = "advanced-5"
)

func (t *SkillTraitJobStyle) UnmarshalText(text []byte) error {
	*t = SkillTraitJobStyle(string(text))
	return nil
}

