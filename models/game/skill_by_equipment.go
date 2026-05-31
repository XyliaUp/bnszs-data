package game

import (
	"bnszs-data/models"
)

// SkillByEquipment 模型
type SkillByEquipment struct {
	models.Record
	Alias                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Skill3Id                       []int32 `bns:"skill3-id;repeat:4;min:-2147483647;default:0" json:"skill3-id" xml:"skill3-id,attr"`
	BlockSkill3Id                  []int32 `bns:"block-skill3-id;repeat:4;min:-2147483647;default:0" json:"block-skill3-id" xml:"block-skill3-id,attr"`
	SkillTreeId                    []int32 `bns:"skill-tree-id;repeat:4;min:-2147483647;default:0" json:"skill-tree-id" xml:"skill-tree-id,attr"`
	ContextScript                  []string `bns:"context-script;repeat:4;max:0" json:"context-script" xml:"context-script,attr"`
	TooltipText                    []string `bns:"tooltip-text;repeat:4;max:0" json:"tooltip-text" xml:"tooltip-text,attr"`
	SkillAttackPowerMinParam1Slot  []int32 `bns:"skill-attack-power-min-param1-slot;repeat:4;min:-2147483647;default:0" json:"skill-attack-power-min-param1-slot" xml:"skill-attack-power-min-param1-slot,attr"`
	SkillAttackPowerMaxParam1Slot  []int32 `bns:"skill-attack-power-max-param1-slot;repeat:4;min:-2147483647;default:0" json:"skill-attack-power-max-param1-slot" xml:"skill-attack-power-max-param1-slot,attr"`
	SkillAttackPowerMinParam2Slot  []int32 `bns:"skill-attack-power-min-param2-slot;repeat:4;min:-2147483647;default:0" json:"skill-attack-power-min-param2-slot" xml:"skill-attack-power-min-param2-slot,attr"`
	SkillAttackPowerMaxParam2Slot  []int32 `bns:"skill-attack-power-max-param2-slot;repeat:4;min:-2147483647;default:0" json:"skill-attack-power-max-param2-slot" xml:"skill-attack-power-max-param2-slot,attr"`
	SkillAttackPowerMinParam3Slot  []int32 `bns:"skill-attack-power-min-param3-slot;repeat:4;min:-2147483647;default:0" json:"skill-attack-power-min-param3-slot" xml:"skill-attack-power-min-param3-slot,attr"`
	SkillAttackPowerMaxParam3Slot  []int32 `bns:"skill-attack-power-max-param3-slot;repeat:4;min:-2147483647;default:0" json:"skill-attack-power-max-param3-slot" xml:"skill-attack-power-max-param3-slot,attr"`
	SkillAttackPowerMinParam4Slot  []int32 `bns:"skill-attack-power-min-param4-slot;repeat:4;min:-2147483647;default:0" json:"skill-attack-power-min-param4-slot" xml:"skill-attack-power-min-param4-slot,attr"`
	SkillAttackPowerMaxParam4Slot  []int32 `bns:"skill-attack-power-max-param4-slot;repeat:4;min:-2147483647;default:0" json:"skill-attack-power-max-param4-slot" xml:"skill-attack-power-max-param4-slot,attr"`
}

// 指定表名
func (SkillByEquipment) TableName() string {
	return "SkillByEquipmentData.xml"
}

// 指定版本
func (SkillByEquipment) TableVersion() string {
	return "0.10"
}

