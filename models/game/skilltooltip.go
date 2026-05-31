package game

import (
	"bnszs-data/models"
)

// Skilltooltip 模型
type Skilltooltip struct {
	models.Record
	Skill                                   string `bns:"skill;max:0" json:"skill" xml:"skill,attr"`
	TooltipGroup                            SkilltooltipTooltipGroup `bns:"tooltip-group;required:true;max:0" json:"tooltip-group" xml:"tooltip-group,attr"`
	EctOrder                                SkilltooltipEctOrder `bns:"ect-order;max:0;default:CTE" json:"ect-order" xml:"ect-order,attr"`
	EctOrderEnglish                         SkilltooltipEctOrderEnglish `bns:"ect-order-english;max:0;default:CTE" json:"ect-order-english" xml:"ect-order-english,attr"`
	EctOrderFrench                          SkilltooltipEctOrderFrench `bns:"ect-order-french;max:0;default:CTE" json:"ect-order-french" xml:"ect-order-french,attr"`
	EctOrderGerman                          SkilltooltipEctOrderGerman `bns:"ect-order-german;max:0;default:CTE" json:"ect-order-german" xml:"ect-order-german,attr"`
	EctOrderRussian                         SkilltooltipEctOrderRussian `bns:"ect-order-russian;max:0;default:CTE" json:"ect-order-russian" xml:"ect-order-russian,attr"`
	EctOrderBportuguese                     SkilltooltipEctOrderBportuguese `bns:"ect-order-bportuguese;max:0;default:CTE" json:"ect-order-bportuguese" xml:"ect-order-bportuguese,attr"`
	EffectAttribute                         string `bns:"effect-attribute;max:0" json:"effect-attribute" xml:"effect-attribute,attr"`
	EffectArg                               []string `bns:"effect-arg;repeat:4;max:70" json:"effect-arg" xml:"effect-arg,attr"`
	ConditionAttribute                      string `bns:"condition-attribute;max:0" json:"condition-attribute" xml:"condition-attribute,attr"`
	ConditionArg                            []string `bns:"condition-arg;repeat:2;max:70" json:"condition-arg" xml:"condition-arg,attr"`
	TargetAttribute                         string `bns:"target-attribute;max:0" json:"target-attribute" xml:"target-attribute,attr"`
	BeforeStanceAttribute                   string `bns:"before-stance-attribute;max:0" json:"before-stance-attribute" xml:"before-stance-attribute,attr"`
	AfterStanceAttribute                    string `bns:"after-stance-attribute;max:0" json:"after-stance-attribute" xml:"after-stance-attribute,attr"`
	DefaultText                             string `bns:"default-text;max:0" json:"default-text" xml:"default-text,attr"`
	AttributeColorText                      string `bns:"attribute-color-text;max:0" json:"attribute-color-text" xml:"attribute-color-text,attr"`
	SkillModifyDiffRepeatCount              int8 `bns:"skill-modify-diff-repeat-count;min:-128;max:127;default:1" json:"skill-modify-diff-repeat-count" xml:"skill-modify-diff-repeat-count,attr"`
	SkillAttackAttributeCoefficientPercent  int16 `bns:"skill-attack-attribute-coefficient-percent;max:1000;default:0" json:"skill-attack-attribute-coefficient-percent" xml:"skill-attack-attribute-coefficient-percent,attr"`
	ItemDefaultText                         string `bns:"item-default-text;max:0" json:"item-default-text" xml:"item-default-text,attr"`
	ItemReplaceText                         string `bns:"item-replace-text;max:0" json:"item-replace-text" xml:"item-replace-text,attr"`
}

// 指定表名
func (Skilltooltip) TableName() string {
	return "SkilltooltipData.xml"
}

// 指定版本
func (Skilltooltip) TableVersion() string {
	return "0.15"
}


// SkilltooltipTooltipGroup 枚举类型定义
type SkilltooltipTooltipGroup string

const (
	SkilltooltipTooltipGroup_M1 SkilltooltipTooltipGroup = "M1"
	SkilltooltipTooltipGroup_M2 SkilltooltipTooltipGroup = "M2"
	SkilltooltipTooltipGroup_SUB SkilltooltipTooltipGroup = "SUB"
	SkilltooltipTooltipGroup_STANCE SkilltooltipTooltipGroup = "STANCE"
	SkilltooltipTooltipGroup_CONDITION SkilltooltipTooltipGroup = "CONDITION"
)

func (t *SkilltooltipTooltipGroup) UnmarshalText(text []byte) error {
	*t = SkilltooltipTooltipGroup(string(text))
	return nil
}


// SkilltooltipEctOrder 枚举类型定义
type SkilltooltipEctOrder string

const (
	SkilltooltipEctOrder_CTE SkilltooltipEctOrder = "CTE"
	SkilltooltipEctOrder_CET SkilltooltipEctOrder = "CET"
	SkilltooltipEctOrder_TCE SkilltooltipEctOrder = "TCE"
	SkilltooltipEctOrder_TEC SkilltooltipEctOrder = "TEC"
	SkilltooltipEctOrder_ECT SkilltooltipEctOrder = "ECT"
	SkilltooltipEctOrder_ETC SkilltooltipEctOrder = "ETC"
)

func (t *SkilltooltipEctOrder) UnmarshalText(text []byte) error {
	*t = SkilltooltipEctOrder(string(text))
	return nil
}


// SkilltooltipEctOrderEnglish 枚举类型定义
type SkilltooltipEctOrderEnglish string

const (
	SkilltooltipEctOrderEnglish_CTE SkilltooltipEctOrderEnglish = "CTE"
	SkilltooltipEctOrderEnglish_CET SkilltooltipEctOrderEnglish = "CET"
	SkilltooltipEctOrderEnglish_TCE SkilltooltipEctOrderEnglish = "TCE"
	SkilltooltipEctOrderEnglish_TEC SkilltooltipEctOrderEnglish = "TEC"
	SkilltooltipEctOrderEnglish_ECT SkilltooltipEctOrderEnglish = "ECT"
	SkilltooltipEctOrderEnglish_ETC SkilltooltipEctOrderEnglish = "ETC"
)

func (t *SkilltooltipEctOrderEnglish) UnmarshalText(text []byte) error {
	*t = SkilltooltipEctOrderEnglish(string(text))
	return nil
}


// SkilltooltipEctOrderFrench 枚举类型定义
type SkilltooltipEctOrderFrench string

const (
	SkilltooltipEctOrderFrench_CTE SkilltooltipEctOrderFrench = "CTE"
	SkilltooltipEctOrderFrench_CET SkilltooltipEctOrderFrench = "CET"
	SkilltooltipEctOrderFrench_TCE SkilltooltipEctOrderFrench = "TCE"
	SkilltooltipEctOrderFrench_TEC SkilltooltipEctOrderFrench = "TEC"
	SkilltooltipEctOrderFrench_ECT SkilltooltipEctOrderFrench = "ECT"
	SkilltooltipEctOrderFrench_ETC SkilltooltipEctOrderFrench = "ETC"
)

func (t *SkilltooltipEctOrderFrench) UnmarshalText(text []byte) error {
	*t = SkilltooltipEctOrderFrench(string(text))
	return nil
}


// SkilltooltipEctOrderGerman 枚举类型定义
type SkilltooltipEctOrderGerman string

const (
	SkilltooltipEctOrderGerman_CTE SkilltooltipEctOrderGerman = "CTE"
	SkilltooltipEctOrderGerman_CET SkilltooltipEctOrderGerman = "CET"
	SkilltooltipEctOrderGerman_TCE SkilltooltipEctOrderGerman = "TCE"
	SkilltooltipEctOrderGerman_TEC SkilltooltipEctOrderGerman = "TEC"
	SkilltooltipEctOrderGerman_ECT SkilltooltipEctOrderGerman = "ECT"
	SkilltooltipEctOrderGerman_ETC SkilltooltipEctOrderGerman = "ETC"
)

func (t *SkilltooltipEctOrderGerman) UnmarshalText(text []byte) error {
	*t = SkilltooltipEctOrderGerman(string(text))
	return nil
}


// SkilltooltipEctOrderRussian 枚举类型定义
type SkilltooltipEctOrderRussian string

const (
	SkilltooltipEctOrderRussian_CTE SkilltooltipEctOrderRussian = "CTE"
	SkilltooltipEctOrderRussian_CET SkilltooltipEctOrderRussian = "CET"
	SkilltooltipEctOrderRussian_TCE SkilltooltipEctOrderRussian = "TCE"
	SkilltooltipEctOrderRussian_TEC SkilltooltipEctOrderRussian = "TEC"
	SkilltooltipEctOrderRussian_ECT SkilltooltipEctOrderRussian = "ECT"
	SkilltooltipEctOrderRussian_ETC SkilltooltipEctOrderRussian = "ETC"
)

func (t *SkilltooltipEctOrderRussian) UnmarshalText(text []byte) error {
	*t = SkilltooltipEctOrderRussian(string(text))
	return nil
}


// SkilltooltipEctOrderBportuguese 枚举类型定义
type SkilltooltipEctOrderBportuguese string

const (
	SkilltooltipEctOrderBportuguese_CTE SkilltooltipEctOrderBportuguese = "CTE"
	SkilltooltipEctOrderBportuguese_CET SkilltooltipEctOrderBportuguese = "CET"
	SkilltooltipEctOrderBportuguese_TCE SkilltooltipEctOrderBportuguese = "TCE"
	SkilltooltipEctOrderBportuguese_TEC SkilltooltipEctOrderBportuguese = "TEC"
	SkilltooltipEctOrderBportuguese_ECT SkilltooltipEctOrderBportuguese = "ECT"
	SkilltooltipEctOrderBportuguese_ETC SkilltooltipEctOrderBportuguese = "ETC"
)

func (t *SkilltooltipEctOrderBportuguese) UnmarshalText(text []byte) error {
	*t = SkilltooltipEctOrderBportuguese(string(text))
	return nil
}

