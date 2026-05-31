package game

import (
	"bnszs-data/models"
)

// Itemskill 模型
type Itemskill struct {
	models.Record
	Alias                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SkillId                  int32 `bns:"skill-id;required:true;min:-2147483647" json:"skill-id" xml:"skill-id,attr"`
	SkillVariationId         []int8 `bns:"skill-variation-id;repeat:8;min:-128;max:127;default:0" json:"skill-variation-id" xml:"skill-variation-id,attr"`
	IncludeInheritanceSkill  bool `bns:"include-inheritance-skill;max:0;default:n" json:"include-inheritance-skill" xml:"include-inheritance-skill,attr"`
	ItemSimSkill             string `bns:"item-sim-skill;max:0" json:"item-sim-skill" xml:"item-sim-skill,attr"`
	Name2                    string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Description2             string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	ItemSkillTooltip         string `bns:"item-skill-tooltip;max:0" json:"item-skill-tooltip" xml:"item-skill-tooltip,attr"`
}

// 指定表名
func (Itemskill) TableName() string {
	return "ItemskillData.xml"
}

// 指定版本
func (Itemskill) TableVersion() string {
	return "0.13"
}

