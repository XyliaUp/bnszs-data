package game

import (
	"bnszs-data/models"
)

// Slatestone 模型
type Slatestone struct {
	models.Record
	Id                     int16 `bns:"id;key:true;required:true;min:1;max:32000" json:"id" xml:"id,attr"`
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                   string `bns:"name;required:true;max:0" json:"name" xml:"name,attr"`
	Group                  int16 `bns:"group;min:-32768;max:32767;default:0" json:"group" xml:"group,attr"`
	Grade                  int8 `bns:"grade;min:-128;max:127;default:0" json:"grade" xml:"grade,attr"`
	DuplicationPermission  bool `bns:"duplication-permission;max:0;default:n" json:"duplication-permission" xml:"duplication-permission,attr"`
	ModifyAbility          SlatestoneModifyAbility `bns:"modify-ability;repeat:4;max:0;default:none" json:"modify-ability" xml:"modify-ability,attr"`
	InitAbilityValue       []int32 `bns:"init-ability-value;repeat:4;min:-2147483647;default:0" json:"init-ability-value" xml:"init-ability-value,attr"`
	UnitAbilityValue       []int32 `bns:"unit-ability-value;repeat:4;min:-2147483647;default:0" json:"unit-ability-value" xml:"unit-ability-value,attr"`
	MaxAbilityValue        []int32 `bns:"max-ability-value;repeat:4;min:-2147483647;default:0" json:"max-ability-value" xml:"max-ability-value,attr"`
	InitAbilityBaseValue   []int32 `bns:"init-ability-base-value;repeat:4;min:-2147483647;default:0" json:"init-ability-base-value" xml:"init-ability-base-value,attr"`
	UnitAbilityBaseValue   []int32 `bns:"unit-ability-base-value;repeat:4;min:-2147483647;default:0" json:"unit-ability-base-value" xml:"unit-ability-base-value,attr"`
	MaxAbilityBaseValue    []int32 `bns:"max-ability-base-value;repeat:4;min:-2147483647;default:0" json:"max-ability-base-value" xml:"max-ability-base-value,attr"`
	Icon                   models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	IconCase               models.Icon `bns:"icon-case;max:32767" json:"icon-case" xml:"icon-case,attr"`
}

// 指定表名
func (Slatestone) TableName() string {
	return "SlatestoneData.xml"
}

// 指定版本
func (Slatestone) TableVersion() string {
	return "2.0"
}


// SlatestoneModifyAbility 枚举类型定义
type SlatestoneModifyAbility string

const (
	SlatestoneModifyAbility_NONE SlatestoneModifyAbility = "none"
	SlatestoneModifyAbility_ATTACK_POWER_CREATURE_MIN_MAX SlatestoneModifyAbility = "attack-power-creature-min-max"
	SlatestoneModifyAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX SlatestoneModifyAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	SlatestoneModifyAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX SlatestoneModifyAbility = "pvp-attack-power-creature-min-max"
	SlatestoneModifyAbility_ATTACK_HIT_VALUE SlatestoneModifyAbility = "attack-hit-value"
	SlatestoneModifyAbility_ATTACK_CRITICAL_VALUE SlatestoneModifyAbility = "attack-critical-value"
	SlatestoneModifyAbility_ATTACK_CRITICAL_DAMAGE_VALUE SlatestoneModifyAbility = "attack-critical-damage-value"
	SlatestoneModifyAbility_ATTACK_ATTRIBUTE_VALUE SlatestoneModifyAbility = "attack-attribute-value"
	SlatestoneModifyAbility_ATTACK_PIERCE_VALUE SlatestoneModifyAbility = "attack-pierce-value"
	SlatestoneModifyAbility_ABNORMAL_ATTACK_POWER_VALUE SlatestoneModifyAbility = "abnormal-attack-power-value"
	SlatestoneModifyAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-1-attack-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-2-attack-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-3-attack-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-4-attack-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-5-attack-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-6-attack-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-7-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-1-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-2-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-3-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-4-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-5-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-6-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-7-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-8-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-9-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-10-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-11-attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-12-attack-damage-modify-percent"
	SlatestoneModifyAbility_MAX_HP SlatestoneModifyAbility = "max-hp"
	SlatestoneModifyAbility_DEFEND_POWER_CREATURE_VALUE SlatestoneModifyAbility = "defend-power-creature-value"
	SlatestoneModifyAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE SlatestoneModifyAbility = "pve-boss-level-npc-defend-power-creature-value"
	SlatestoneModifyAbility_PVP_DEFEND_POWER_CREATURE_VALUE SlatestoneModifyAbility = "pvp-defend-power-creature-value"
	SlatestoneModifyAbility_DEFEND_DODGE_VALUE SlatestoneModifyAbility = "defend-dodge-value"
	SlatestoneModifyAbility_DEFEND_PARRY_VALUE SlatestoneModifyAbility = "defend-parry-value"
	SlatestoneModifyAbility_DEFEND_CRITICAL_VALUE SlatestoneModifyAbility = "defend-critical-value"
	SlatestoneModifyAbility_HP_REGEN SlatestoneModifyAbility = "hp-regen"
	SlatestoneModifyAbility_HEAL_POWER_VALUE SlatestoneModifyAbility = "heal-power-value"
	SlatestoneModifyAbility_ABNORMAL_DEFEND_POWER_VALUE SlatestoneModifyAbility = "abnormal-defend-power-value"
	SlatestoneModifyAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-1-defend-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-2-defend-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-3-defend-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-4-defend-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-5-defend-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-6-defend-damage-modify-percent"
	SlatestoneModifyAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "race-type-7-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-1-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-2-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-3-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-4-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-5-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-6-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-7-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-8-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-9-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-10-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-11-defend-damage-modify-percent"
	SlatestoneModifyAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attribute-type-12-defend-damage-modify-percent"
	SlatestoneModifyAbility_R_ATTACK_STIFF_DURATION_VALUE SlatestoneModifyAbility = "r-attack-stiff-duration-value"
	SlatestoneModifyAbility_R_DEFEND_STIFF_DURATION_VALUE SlatestoneModifyAbility = "r-defend-stiff-duration-value"
	SlatestoneModifyAbility_R_ATTACK_CONCENTRATE_VALUE SlatestoneModifyAbility = "r-attack-concentrate-value"
	SlatestoneModifyAbility_R_AOE_DEFEND_POWER_VALUE SlatestoneModifyAbility = "r-aoe-defend-power-value"
	SlatestoneModifyAbility_R_DEFEND_STRENGTH_CREATURE_VALUE SlatestoneModifyAbility = "r-defend-strength-creature-value"
	SlatestoneModifyAbility_R_ATTACK_PRECISE_CREATURE_VALUE SlatestoneModifyAbility = "r-attack-precise-creature-value"
	SlatestoneModifyAbility_R_ATTACK_AOE_PIERCE_VALUE SlatestoneModifyAbility = "r-attack-aoe-pierce-value"
	SlatestoneModifyAbility_R_ATTACK_ABNORMAL_HIT_VALUE SlatestoneModifyAbility = "r-attack-abnormal-hit-value"
	SlatestoneModifyAbility_R_DEFEND_ABNORMAL_DODGE_VALUE SlatestoneModifyAbility = "r-defend-abnormal-dodge-value"
	SlatestoneModifyAbility_R_SUPPORT_POWER_VALUE SlatestoneModifyAbility = "r-support-power-value"
	SlatestoneModifyAbility_DEFEND_CRITICAL_DAMAGE_VALUE SlatestoneModifyAbility = "defend-critical-damage-value"
	SlatestoneModifyAbility_ATTACK_ATTRIBUTE_BASE_PERCENT SlatestoneModifyAbility = "attack-attribute-base-percent"
	SlatestoneModifyAbility_ATTACK_CRITICAL_DAMAGE_PERCENT SlatestoneModifyAbility = "attack-critical-damage-percent"
	SlatestoneModifyAbility_ATTACK_DAMAGE_MODIFY_PERCENT SlatestoneModifyAbility = "attack-damage-modify-percent"
	SlatestoneModifyAbility_ATTACK_CRITICAL_BASE_PERCENT SlatestoneModifyAbility = "attack-critical-base-percent"
	SlatestoneModifyAbility_ATTACK_ABNORMAL_HIT_VALUE SlatestoneModifyAbility = "attack-abnormal-hit-value"
	SlatestoneModifyAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE SlatestoneModifyAbility = "defend-abnormal-resistance-value"
)

func (t *SlatestoneModifyAbility) UnmarshalText(text []byte) error {
	*t = SlatestoneModifyAbility(string(text))
	return nil
}

