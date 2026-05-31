package game

import (
	"bnszs-data/models"
)

// ItemCombat 模型
type ItemCombat struct {
	models.Record
	Alias                       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	JobStyle                    ItemCombatJobStyle `bns:"job-style;max:0;default:base-1" json:"job-style" xml:"job-style,attr"`
	ItemSkill                   []string `bns:"item-skill;repeat:16;max:0" json:"item-skill" xml:"item-skill,attr"`
	ItemSkillSecond             []string `bns:"item-skill-second;repeat:16;max:0" json:"item-skill-second" xml:"item-skill-second,attr"`
	ItemSkillThird              []string `bns:"item-skill-third;repeat:16;max:0" json:"item-skill-third" xml:"item-skill-third,attr"`
	SkillBuildUpParentSkill3Id  []int32 `bns:"skill-build-up-parent-skill3-id;repeat:3;default:0" json:"skill-build-up-parent-skill3-id" xml:"skill-build-up-parent-skill3-id,attr"`
	SkillBuildUpLevel           []int8 `bns:"skill-build-up-level;repeat:3;min:1;max:30;default:1" json:"skill-build-up-level" xml:"skill-build-up-level,attr"`
	SkillModifyInfoGroup        string `bns:"skill-modify-info-group;max:0" json:"skill-modify-info-group" xml:"skill-modify-info-group,attr"`
}

// 指定表名
func (ItemCombat) TableName() string {
	return "ItemCombatData.xml"
}

// 指定版本
func (ItemCombat) TableVersion() string {
	return "3.0"
}


// ItemCombatJobStyle 枚举类型定义
type ItemCombatJobStyle string

const (
	ItemCombatJobStyle_BASE_1 ItemCombatJobStyle = "base-1"
	ItemCombatJobStyle_BASE_2 ItemCombatJobStyle = "base-2"
	ItemCombatJobStyle_BASE_3 ItemCombatJobStyle = "base-3"
	ItemCombatJobStyle_BASE_4 ItemCombatJobStyle = "base-4"
	ItemCombatJobStyle_BASE_5 ItemCombatJobStyle = "base-5"
	ItemCombatJobStyle_ADVANCED_1 ItemCombatJobStyle = "advanced-1"
	ItemCombatJobStyle_ADVANCED_2 ItemCombatJobStyle = "advanced-2"
	ItemCombatJobStyle_ADVANCED_3 ItemCombatJobStyle = "advanced-3"
	ItemCombatJobStyle_ADVANCED_4 ItemCombatJobStyle = "advanced-4"
	ItemCombatJobStyle_ADVANCED_5 ItemCombatJobStyle = "advanced-5"
)

func (t *ItemCombatJobStyle) UnmarshalText(text []byte) error {
	*t = ItemCombatJobStyle(string(text))
	return nil
}

