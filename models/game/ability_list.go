package game

import (
	"bnszs-data/models"
)

// AbilityList 模型
type AbilityList struct {
	models.Record
	Id                        int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	ImproveLevel              int8 `bns:"improve-level;key:true;max:127;default:0" json:"improve-level" xml:"improve-level,attr"`
	Alias                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Ability                   AbilityListAbility `bns:"ability;repeat:20;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityWeight             []int16 `bns:"ability-weight;repeat:20;max:32768;default:0" json:"ability-weight" xml:"ability-weight,attr"`
	AbilityTotalWeight        int32 `bns:"ability-total-weight;min:-2147483647;default:0" json:"ability-total-weight" xml:"ability-total-weight,attr"`
	AbilityTotalCount         int8 `bns:"ability-total-count;min:-128;max:127;default:0" json:"ability-total-count" xml:"ability-total-count,attr"`
	AbilityValueMin           []int32 `bns:"ability-value-min;repeat:20;default:0" json:"ability-value-min" xml:"ability-value-min,attr"`
	AbilityValueMax           []int32 `bns:"ability-value-max;repeat:20;default:0" json:"ability-value-max" xml:"ability-value-max,attr"`
	AbilityValueDistribution  []string `bns:"ability-value-distribution;repeat:20;max:0" json:"ability-value-distribution" xml:"ability-value-distribution,attr"`
	DrawEnable                bool `bns:"draw-enable;max:0;default:n" json:"draw-enable" xml:"draw-enable,attr"`
}

// 指定表名
func (AbilityList) TableName() string {
	return "AbilityListData.xml"
}

// 指定版本
func (AbilityList) TableVersion() string {
	return "6.0"
}


// AbilityListAbility 枚举类型定义
type AbilityListAbility string

const (
	AbilityListAbility_NONE AbilityListAbility = "none"
	AbilityListAbility_ATTACK_POWER_EQUIP_MIN_AND_MAX AbilityListAbility = "attack-power-equip-min-and-max"
	AbilityListAbility_DEFEND_POWER_EQUIP_VALUE AbilityListAbility = "defend-power-equip-value"
	AbilityListAbility_DEFEND_RESIST_POWER_EQUIP_VALUE AbilityListAbility = "defend-resist-power-equip-value"
	AbilityListAbility_ATTACK_HIT_BASE_PERCENT AbilityListAbility = "attack-hit-base-percent"
	AbilityListAbility_ATTACK_HIT_VALUE AbilityListAbility = "attack-hit-value"
	AbilityListAbility_ATTACK_CRITICAL_BASE_PERCENT AbilityListAbility = "attack-critical-base-percent"
	AbilityListAbility_ATTACK_CRITICAL_VALUE AbilityListAbility = "attack-critical-value"
	AbilityListAbility_DEFEND_CRITICAL_BASE_PERCENT AbilityListAbility = "defend-critical-base-percent"
	AbilityListAbility_DEFEND_CRITICAL_VALUE AbilityListAbility = "defend-critical-value"
	AbilityListAbility_DEFEND_DODGE_BASE_PERCENT AbilityListAbility = "defend-dodge-base-percent"
	AbilityListAbility_DEFEND_DODGE_VALUE AbilityListAbility = "defend-dodge-value"
	AbilityListAbility_DEFEND_PARRY_BASE_PERCENT AbilityListAbility = "defend-parry-base-percent"
	AbilityListAbility_DEFEND_PARRY_VALUE AbilityListAbility = "defend-parry-value"
	AbilityListAbility_ATTACK_STIFF_DURATION_BASE_PERCENT AbilityListAbility = "attack-stiff-duration-base-percent"
	AbilityListAbility_ATTACK_STIFF_DURATION_VALUE AbilityListAbility = "attack-stiff-duration-value"
	AbilityListAbility_DEFEND_STIFF_DURATION_BASE_PERCENT AbilityListAbility = "defend-stiff-duration-base-percent"
	AbilityListAbility_DEFEND_STIFF_DURATION_VALUE AbilityListAbility = "defend-stiff-duration-value"
	AbilityListAbility_CAST_DURATION_BASE_PERCENT AbilityListAbility = "cast-duration-base-percent"
	AbilityListAbility_CAST_DURATION_VALUE AbilityListAbility = "cast-duration-value"
	AbilityListAbility_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT AbilityListAbility = "defend-physical-damage-reduce-percent"
	AbilityListAbility_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT AbilityListAbility = "defend-force-damage-reduce-percent"
	AbilityListAbility_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attack-damage-modify-percent"
	AbilityListAbility_ATTACK_DAMAGE_MODIFY_DIFF AbilityListAbility = "attack-damage-modify-diff"
	AbilityListAbility_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "defend-damage-modify-percent"
	AbilityListAbility_DEFEND_DAMAGE_MODIFY_DIFF AbilityListAbility = "defend-damage-modify-diff"
	AbilityListAbility_MAX_HP AbilityListAbility = "max-hp"
	AbilityListAbility_HP_REGEN AbilityListAbility = "hp-regen"
	AbilityListAbility_HP_REGEN_COMBAT AbilityListAbility = "hp-regen-combat"
	AbilityListAbility_ATTACK_PIERCE_VALUE AbilityListAbility = "attack-pierce-value"
	AbilityListAbility_ATTACK_CONCENTRATE_VALUE AbilityListAbility = "attack-concentrate-value"
	AbilityListAbility_DEFEND_PERFECT_PARRY_REDUCE_PERCENT AbilityListAbility = "defend-perfect-parry-reduce-percent"
	AbilityListAbility_DEFEND_COUNTER_REDUCE_PERCENT AbilityListAbility = "defend-counter-reduce-percent"
	AbilityListAbility_ATTACK_CRITICAL_DAMAGE_PERCENT AbilityListAbility = "attack-critical-damage-percent"
	AbilityListAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN_AND_MAX AbilityListAbility = "pve-boss-level-npc-attack-power-equip-min-and-max"
	AbilityListAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE AbilityListAbility = "pve-boss-level-npc-defend-power-equip-value"
	AbilityListAbility_PVP_ATTACK_POWER_EQUIP_MIN_AND_MAX AbilityListAbility = "pvp-attack-power-equip-min-and-max"
	AbilityListAbility_PVP_DEFEND_POWER_EQUIP_VALUE AbilityListAbility = "pvp-defend-power-equip-value"
	AbilityListAbility_ATTACK_CRITICAL_DAMAGE_VALUE AbilityListAbility = "attack-critical-damage-value"
	AbilityListAbility_MAX_GUARD_GAUGE AbilityListAbility = "max-guard-gauge"
	AbilityListAbility_ATTACK_ATTRIBUTE_VALUE AbilityListAbility = "attack-attribute-value"
	AbilityListAbility_R_ATTACK_STIFF_DURATION_EQUIP_VALUE AbilityListAbility = "r-attack-stiff-duration-equip-value"
	AbilityListAbility_R_DEFEND_STIFF_DURATION_EQUIP_VALUE AbilityListAbility = "r-defend-stiff-duration-equip-value"
	AbilityListAbility_R_AOE_DEFEND_POWER_VALUE_EQUIP AbilityListAbility = "r-aoe-defend-power-value-equip"
	AbilityListAbility_R_HEAL_POWER_EQUIP_VALUE AbilityListAbility = "r-heal-power-equip-value"
	AbilityListAbility_R_DEFEND_STRENGTH_EQUIP_VALUE AbilityListAbility = "r-defend-strength-equip-value"
	AbilityListAbility_R_ATTACK_PRECISE_EQUIP_VALUE AbilityListAbility = "r-attack-precise-equip-value"
	AbilityListAbility_R_ATTACK_AOE_PIERCE_VALUE_EQUIP AbilityListAbility = "r-attack-aoe-pierce-value-equip"
	AbilityListAbility_R_ATTACK_ABNORMAL_HIT_EQUIP_VALUE AbilityListAbility = "r-attack-abnormal-hit-equip-value"
	AbilityListAbility_R_DEFEND_ABNORMAL_DODGE_EQUIP_VALUE AbilityListAbility = "r-defend-abnormal-dodge-equip-value"
	AbilityListAbility_R_SUPPORT_POWER_EQUIP_VALUE AbilityListAbility = "r-support-power-equip-value"
	AbilityListAbility_R_HYPERMOVE_POWER_EQUIP_VALUE AbilityListAbility = "r-hypermove-power-equip-value"
	AbilityListAbility_ATTACK_ATTRIBUTE_BASE_PERCENT AbilityListAbility = "attack-attribute-base-percent"
	AbilityListAbility_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT AbilityListAbility = "defend-difficulty-type-damage-reduce-percent"
	AbilityListAbility_ATTACK_ATTRIBUTE_VALUE_EQUIP AbilityListAbility = "attack-attribute-value-equip"
	AbilityListAbility_ABNORMAL_ATTACK_POWER_VALUE_EQUIP AbilityListAbility = "abnormal-attack-power-value-equip"
	AbilityListAbility_ABNORMAL_DEFEND_POWER_VALUE AbilityListAbility = "abnormal-defend-power-value"
	AbilityListAbility_HEAL_POWER_VALUE AbilityListAbility = "heal-power-value"
	AbilityListAbility_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP AbilityListAbility = "attack-critical-damage-value-equip"
	AbilityListAbility_ATTACK_PIERCE_BASE_PERCENT AbilityListAbility = "attack-pierce-base-percent"
	AbilityListAbility_ABNORMAL_ATTACK_BASE_PERCENT AbilityListAbility = "abnormal-attack-base-percent"
	AbilityListAbility_ABNORMAL_ATTACK_POWER_VALUE AbilityListAbility = "abnormal-attack-power-value"
	AbilityListAbility_ABNORMAL_DEFEND_BASE_PERCENT AbilityListAbility = "abnormal-defend-base-percent"
	AbilityListAbility_HEAL_POWER_BASE_PERCENT AbilityListAbility = "heal-power-base-percent"
	AbilityListAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-1-attack-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-2-attack-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-3-attack-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-4-attack-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-5-attack-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-6-attack-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-7-attack-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-1-defend-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-2-defend-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-3-defend-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-4-defend-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-5-defend-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-6-defend-damage-modify-percent"
	AbilityListAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "race-type-7-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-1-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-2-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-3-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-4-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-5-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-6-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-7-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-8-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-9-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-10-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-11-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-12-attack-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-1-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-2-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-3-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-4-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-5-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-6-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-7-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-8-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-9-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-10-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-11-defend-damage-modify-percent"
	AbilityListAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT AbilityListAbility = "attribute-type-12-defend-damage-modify-percent"
	AbilityListAbility_DEFEND_CRITICAL_DAMAGE_VALUE AbilityListAbility = "defend-critical-damage-value"
	AbilityListAbility_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP AbilityListAbility = "defend-critical-damage-value-equip"
	AbilityListAbility_ATTACK_PARRY_PIERCE_PERCENT AbilityListAbility = "attack-parry-pierce-percent"
	AbilityListAbility_DEFEND_CRITICAL_DAMAGE_PERCENT AbilityListAbility = "defend-critical-damage-percent"
	AbilityListAbility_JOB_ABILITY_1 AbilityListAbility = "job-ability-1"
	AbilityListAbility_JOB_ABILITY_2 AbilityListAbility = "job-ability-2"
	AbilityListAbility_HEAL_POWER_DIFF AbilityListAbility = "heal-power-diff"
	AbilityListAbility_AOE_DEFEND_BASE_PERCENT AbilityListAbility = "aoe-defend-base-percent"
	AbilityListAbility_AOE_DEFEND_POWER_VALUE AbilityListAbility = "aoe-defend-power-value"
	AbilityListAbility_HATE_POWER_EQUIP_VALUE AbilityListAbility = "hate-power-equip-value"
	AbilityListAbility_ADDITIONAL_EXP_DIFF_BY_KILL AbilityListAbility = "additional-exp-diff-by-kill"
	AbilityListAbility_ADDITIONAL_EXP_PERCENT_BY_KILL AbilityListAbility = "additional-exp-percent-by-kill"
	AbilityListAbility_ATTACK_ABNORMAL_HIT_EQUIP_VALUE AbilityListAbility = "attack-abnormal-hit-equip-value"
	AbilityListAbility_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE AbilityListAbility = "defend-abnormal-resistance-equip-value"
)

func (t *AbilityListAbility) UnmarshalText(text []byte) error {
	*t = AbilityListAbility(string(text))
	return nil
}

