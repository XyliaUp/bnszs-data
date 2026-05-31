package game

import (
	"bnszs-data/models"
)

// RelicOption 模型
type RelicOption struct {
	models.Record
	Id                      int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Ability                 RelicOptionAbility `bns:"ability;repeat:60;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValueMin         []int32 `bns:"ability-value-min;repeat:60;min:1;max:1000000;default:1" json:"ability-value-min" xml:"ability-value-min,attr"`
	AbilityValueMax         []int32 `bns:"ability-value-max;repeat:60;min:1;max:1000000;default:1" json:"ability-value-max" xml:"ability-value-max,attr"`
	AbilityValueBaseMin     []int32 `bns:"ability-value-base-min;repeat:60;min:1;max:1000000;default:1" json:"ability-value-base-min" xml:"ability-value-base-min,attr"`
	AbilityValueBaseMax     []int32 `bns:"ability-value-base-max;repeat:60;min:1;max:1000000;default:1" json:"ability-value-base-max" xml:"ability-value-base-max,attr"`
	EnhanceAbilityValueMin  []int32 `bns:"enhance-ability-value-min;repeat:60;min:1;max:1000000;default:1" json:"enhance-ability-value-min" xml:"enhance-ability-value-min,attr"`
	EnhanceAbilityValueMax  []int32 `bns:"enhance-ability-value-max;repeat:60;min:1;max:1000000;default:1" json:"enhance-ability-value-max" xml:"enhance-ability-value-max,attr"`
}

// 指定表名
func (RelicOption) TableName() string {
	return "RelicOptionData.xml"
}

// 指定版本
func (RelicOption) TableVersion() string {
	return "5.0"
}


// RelicOptionAbility 枚举类型定义
type RelicOptionAbility string

const (
	RelicOptionAbility_NONE RelicOptionAbility = "none"
	RelicOptionAbility_ATTACK_POWER_CREATURE_MIN_MAX RelicOptionAbility = "attack-power-creature-min-max"
	RelicOptionAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX RelicOptionAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	RelicOptionAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX RelicOptionAbility = "pvp-attack-power-creature-min-max"
	RelicOptionAbility_ATTACK_HIT_VALUE RelicOptionAbility = "attack-hit-value"
	RelicOptionAbility_ATTACK_CRITICAL_VALUE RelicOptionAbility = "attack-critical-value"
	RelicOptionAbility_ATTACK_CRITICAL_DAMAGE_VALUE RelicOptionAbility = "attack-critical-damage-value"
	RelicOptionAbility_ATTACK_ATTRIBUTE_VALUE RelicOptionAbility = "attack-attribute-value"
	RelicOptionAbility_ATTACK_PIERCE_VALUE RelicOptionAbility = "attack-pierce-value"
	RelicOptionAbility_ABNORMAL_ATTACK_POWER_VALUE RelicOptionAbility = "abnormal-attack-power-value"
	RelicOptionAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-1-attack-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-2-attack-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-3-attack-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-4-attack-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-5-attack-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-6-attack-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-7-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-1-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-2-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-3-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-4-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-5-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-6-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-7-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-8-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-9-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-10-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-11-attack-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-12-attack-damage-modify-percent"
	RelicOptionAbility_MAX_HP RelicOptionAbility = "max-hp"
	RelicOptionAbility_DEFEND_POWER_CREATURE_VALUE RelicOptionAbility = "defend-power-creature-value"
	RelicOptionAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE RelicOptionAbility = "pve-boss-level-npc-defend-power-creature-value"
	RelicOptionAbility_PVP_DEFEND_POWER_CREATURE_VALUE RelicOptionAbility = "pvp-defend-power-creature-value"
	RelicOptionAbility_DEFEND_DODGE_VALUE RelicOptionAbility = "defend-dodge-value"
	RelicOptionAbility_DEFEND_PARRY_VALUE RelicOptionAbility = "defend-parry-value"
	RelicOptionAbility_DEFEND_CRITICAL_VALUE RelicOptionAbility = "defend-critical-value"
	RelicOptionAbility_HP_REGEN RelicOptionAbility = "hp-regen"
	RelicOptionAbility_HEAL_POWER_VALUE RelicOptionAbility = "heal-power-value"
	RelicOptionAbility_ABNORMAL_DEFEND_POWER_VALUE RelicOptionAbility = "abnormal-defend-power-value"
	RelicOptionAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-1-defend-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-2-defend-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-3-defend-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-4-defend-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-5-defend-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-6-defend-damage-modify-percent"
	RelicOptionAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "race-type-7-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-1-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-2-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-3-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-4-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-5-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-6-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-7-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-8-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-9-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-10-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-11-defend-damage-modify-percent"
	RelicOptionAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attribute-type-12-defend-damage-modify-percent"
	RelicOptionAbility_R_ATTACK_STIFF_DURATION_VALUE RelicOptionAbility = "r-attack-stiff-duration-value"
	RelicOptionAbility_R_DEFEND_STIFF_DURATION_VALUE RelicOptionAbility = "r-defend-stiff-duration-value"
	RelicOptionAbility_R_ATTACK_CONCENTRATE_VALUE RelicOptionAbility = "r-attack-concentrate-value"
	RelicOptionAbility_R_AOE_DEFEND_POWER_VALUE RelicOptionAbility = "r-aoe-defend-power-value"
	RelicOptionAbility_R_DEFEND_STRENGTH_CREATURE_VALUE RelicOptionAbility = "r-defend-strength-creature-value"
	RelicOptionAbility_R_ATTACK_PRECISE_CREATURE_VALUE RelicOptionAbility = "r-attack-precise-creature-value"
	RelicOptionAbility_R_ATTACK_AOE_PIERCE_VALUE RelicOptionAbility = "r-attack-aoe-pierce-value"
	RelicOptionAbility_R_ATTACK_ABNORMAL_HIT_VALUE RelicOptionAbility = "r-attack-abnormal-hit-value"
	RelicOptionAbility_R_DEFEND_ABNORMAL_DODGE_VALUE RelicOptionAbility = "r-defend-abnormal-dodge-value"
	RelicOptionAbility_R_SUPPORT_POWER_VALUE RelicOptionAbility = "r-support-power-value"
	RelicOptionAbility_DEFEND_CRITICAL_DAMAGE_VALUE RelicOptionAbility = "defend-critical-damage-value"
	RelicOptionAbility_ATTACK_ATTRIBUTE_BASE_PERCENT RelicOptionAbility = "attack-attribute-base-percent"
	RelicOptionAbility_ATTACK_CRITICAL_DAMAGE_PERCENT RelicOptionAbility = "attack-critical-damage-percent"
	RelicOptionAbility_ATTACK_DAMAGE_MODIFY_PERCENT RelicOptionAbility = "attack-damage-modify-percent"
	RelicOptionAbility_ATTACK_CRITICAL_BASE_PERCENT RelicOptionAbility = "attack-critical-base-percent"
	RelicOptionAbility_ATTACK_ABNORMAL_HIT_VALUE RelicOptionAbility = "attack-abnormal-hit-value"
	RelicOptionAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE RelicOptionAbility = "defend-abnormal-resistance-value"
)

func (t *RelicOptionAbility) UnmarshalText(text []byte) error {
	*t = RelicOptionAbility(string(text))
	return nil
}

