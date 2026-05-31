package game

import (
	"bnszs-data/models"
)

// ItemRandomAbilitySlot 模型
type ItemRandomAbilitySlot struct {
	models.Record
	Id                         int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Ability                    ItemRandomAbilitySlotAbility `bns:"ability;max:0;default:none" json:"ability" xml:"ability,attr"`
	ValueMin                   int32 `bns:"value-min;min:-2147483647;default:0" json:"value-min" xml:"value-min,attr"`
	ValueMax                   int32 `bns:"value-max;min:-2147483647;default:0" json:"value-max" xml:"value-max,attr"`
	InitialValueMax            int32 `bns:"initial-value-max;min:-2147483647;default:0" json:"initial-value-max" xml:"initial-value-max,attr"`
	ItemAbilitySectionPercent  []int8 `bns:"item-ability-section-percent;repeat:3;min:-128;max:127;default:0" json:"item-ability-section-percent" xml:"item-ability-section-percent,attr"`
	ItemAbilitySection         []string `bns:"item-ability-section;repeat:3;max:0" json:"item-ability-section" xml:"item-ability-section,attr"`
}

// 指定表名
func (ItemRandomAbilitySlot) TableName() string {
	return "ItemRandomAbilitySlotData.xml"
}

// 指定版本
func (ItemRandomAbilitySlot) TableVersion() string {
	return "0.3"
}


// ItemRandomAbilitySlotAbility 枚举类型定义
type ItemRandomAbilitySlotAbility string

const (
	ItemRandomAbilitySlotAbility_NONE ItemRandomAbilitySlotAbility = "none"
	ItemRandomAbilitySlotAbility_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemRandomAbilitySlotAbility = "attack-power-equip-min-and-max"
	ItemRandomAbilitySlotAbility_DEFEND_POWER_EQUIP_VALUE ItemRandomAbilitySlotAbility = "defend-power-equip-value"
	ItemRandomAbilitySlotAbility_DEFEND_RESIST_POWER_EQUIP_VALUE ItemRandomAbilitySlotAbility = "defend-resist-power-equip-value"
	ItemRandomAbilitySlotAbility_ATTACK_HIT_BASE_PERCENT ItemRandomAbilitySlotAbility = "attack-hit-base-percent"
	ItemRandomAbilitySlotAbility_ATTACK_HIT_VALUE ItemRandomAbilitySlotAbility = "attack-hit-value"
	ItemRandomAbilitySlotAbility_ATTACK_CRITICAL_BASE_PERCENT ItemRandomAbilitySlotAbility = "attack-critical-base-percent"
	ItemRandomAbilitySlotAbility_ATTACK_CRITICAL_VALUE ItemRandomAbilitySlotAbility = "attack-critical-value"
	ItemRandomAbilitySlotAbility_DEFEND_CRITICAL_BASE_PERCENT ItemRandomAbilitySlotAbility = "defend-critical-base-percent"
	ItemRandomAbilitySlotAbility_DEFEND_CRITICAL_VALUE ItemRandomAbilitySlotAbility = "defend-critical-value"
	ItemRandomAbilitySlotAbility_DEFEND_DODGE_BASE_PERCENT ItemRandomAbilitySlotAbility = "defend-dodge-base-percent"
	ItemRandomAbilitySlotAbility_DEFEND_DODGE_VALUE ItemRandomAbilitySlotAbility = "defend-dodge-value"
	ItemRandomAbilitySlotAbility_DEFEND_PARRY_BASE_PERCENT ItemRandomAbilitySlotAbility = "defend-parry-base-percent"
	ItemRandomAbilitySlotAbility_DEFEND_PARRY_VALUE ItemRandomAbilitySlotAbility = "defend-parry-value"
	ItemRandomAbilitySlotAbility_ATTACK_STIFF_DURATION_BASE_PERCENT ItemRandomAbilitySlotAbility = "attack-stiff-duration-base-percent"
	ItemRandomAbilitySlotAbility_ATTACK_STIFF_DURATION_VALUE ItemRandomAbilitySlotAbility = "attack-stiff-duration-value"
	ItemRandomAbilitySlotAbility_DEFEND_STIFF_DURATION_BASE_PERCENT ItemRandomAbilitySlotAbility = "defend-stiff-duration-base-percent"
	ItemRandomAbilitySlotAbility_DEFEND_STIFF_DURATION_VALUE ItemRandomAbilitySlotAbility = "defend-stiff-duration-value"
	ItemRandomAbilitySlotAbility_CAST_DURATION_BASE_PERCENT ItemRandomAbilitySlotAbility = "cast-duration-base-percent"
	ItemRandomAbilitySlotAbility_CAST_DURATION_VALUE ItemRandomAbilitySlotAbility = "cast-duration-value"
	ItemRandomAbilitySlotAbility_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT ItemRandomAbilitySlotAbility = "defend-physical-damage-reduce-percent"
	ItemRandomAbilitySlotAbility_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT ItemRandomAbilitySlotAbility = "defend-force-damage-reduce-percent"
	ItemRandomAbilitySlotAbility_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTACK_DAMAGE_MODIFY_DIFF ItemRandomAbilitySlotAbility = "attack-damage-modify-diff"
	ItemRandomAbilitySlotAbility_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_DEFEND_DAMAGE_MODIFY_DIFF ItemRandomAbilitySlotAbility = "defend-damage-modify-diff"
	ItemRandomAbilitySlotAbility_MAX_HP ItemRandomAbilitySlotAbility = "max-hp"
	ItemRandomAbilitySlotAbility_HP_REGEN ItemRandomAbilitySlotAbility = "hp-regen"
	ItemRandomAbilitySlotAbility_HP_REGEN_COMBAT ItemRandomAbilitySlotAbility = "hp-regen-combat"
	ItemRandomAbilitySlotAbility_ATTACK_PIERCE_VALUE ItemRandomAbilitySlotAbility = "attack-pierce-value"
	ItemRandomAbilitySlotAbility_ATTACK_CONCENTRATE_VALUE ItemRandomAbilitySlotAbility = "attack-concentrate-value"
	ItemRandomAbilitySlotAbility_DEFEND_PERFECT_PARRY_REDUCE_PERCENT ItemRandomAbilitySlotAbility = "defend-perfect-parry-reduce-percent"
	ItemRandomAbilitySlotAbility_DEFEND_COUNTER_REDUCE_PERCENT ItemRandomAbilitySlotAbility = "defend-counter-reduce-percent"
	ItemRandomAbilitySlotAbility_ATTACK_CRITICAL_DAMAGE_PERCENT ItemRandomAbilitySlotAbility = "attack-critical-damage-percent"
	ItemRandomAbilitySlotAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemRandomAbilitySlotAbility = "pve-boss-level-npc-attack-power-equip-min-and-max"
	ItemRandomAbilitySlotAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE ItemRandomAbilitySlotAbility = "pve-boss-level-npc-defend-power-equip-value"
	ItemRandomAbilitySlotAbility_PVP_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemRandomAbilitySlotAbility = "pvp-attack-power-equip-min-and-max"
	ItemRandomAbilitySlotAbility_PVP_DEFEND_POWER_EQUIP_VALUE ItemRandomAbilitySlotAbility = "pvp-defend-power-equip-value"
	ItemRandomAbilitySlotAbility_ATTACK_CRITICAL_DAMAGE_VALUE ItemRandomAbilitySlotAbility = "attack-critical-damage-value"
	ItemRandomAbilitySlotAbility_MAX_GUARD_GAUGE ItemRandomAbilitySlotAbility = "max-guard-gauge"
	ItemRandomAbilitySlotAbility_ATTACK_ATTRIBUTE_VALUE ItemRandomAbilitySlotAbility = "attack-attribute-value"
	ItemRandomAbilitySlotAbility_R_ATTACK_STIFF_DURATION_EQUIP_VALUE ItemRandomAbilitySlotAbility = "r-attack-stiff-duration-equip-value"
	ItemRandomAbilitySlotAbility_R_DEFEND_STIFF_DURATION_EQUIP_VALUE ItemRandomAbilitySlotAbility = "r-defend-stiff-duration-equip-value"
	ItemRandomAbilitySlotAbility_R_AOE_DEFEND_POWER_VALUE_EQUIP ItemRandomAbilitySlotAbility = "r-aoe-defend-power-value-equip"
	ItemRandomAbilitySlotAbility_R_HEAL_POWER_EQUIP_VALUE ItemRandomAbilitySlotAbility = "r-heal-power-equip-value"
	ItemRandomAbilitySlotAbility_R_DEFEND_STRENGTH_EQUIP_VALUE ItemRandomAbilitySlotAbility = "r-defend-strength-equip-value"
	ItemRandomAbilitySlotAbility_R_ATTACK_PRECISE_EQUIP_VALUE ItemRandomAbilitySlotAbility = "r-attack-precise-equip-value"
	ItemRandomAbilitySlotAbility_R_ATTACK_AOE_PIERCE_VALUE_EQUIP ItemRandomAbilitySlotAbility = "r-attack-aoe-pierce-value-equip"
	ItemRandomAbilitySlotAbility_R_ATTACK_ABNORMAL_HIT_EQUIP_VALUE ItemRandomAbilitySlotAbility = "r-attack-abnormal-hit-equip-value"
	ItemRandomAbilitySlotAbility_R_DEFEND_ABNORMAL_DODGE_EQUIP_VALUE ItemRandomAbilitySlotAbility = "r-defend-abnormal-dodge-equip-value"
	ItemRandomAbilitySlotAbility_R_SUPPORT_POWER_EQUIP_VALUE ItemRandomAbilitySlotAbility = "r-support-power-equip-value"
	ItemRandomAbilitySlotAbility_R_HYPERMOVE_POWER_EQUIP_VALUE ItemRandomAbilitySlotAbility = "r-hypermove-power-equip-value"
	ItemRandomAbilitySlotAbility_ATTACK_ATTRIBUTE_BASE_PERCENT ItemRandomAbilitySlotAbility = "attack-attribute-base-percent"
	ItemRandomAbilitySlotAbility_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT ItemRandomAbilitySlotAbility = "defend-difficulty-type-damage-reduce-percent"
	ItemRandomAbilitySlotAbility_ATTACK_ATTRIBUTE_VALUE_EQUIP ItemRandomAbilitySlotAbility = "attack-attribute-value-equip"
	ItemRandomAbilitySlotAbility_ABNORMAL_ATTACK_POWER_VALUE_EQUIP ItemRandomAbilitySlotAbility = "abnormal-attack-power-value-equip"
	ItemRandomAbilitySlotAbility_ABNORMAL_DEFEND_POWER_VALUE ItemRandomAbilitySlotAbility = "abnormal-defend-power-value"
	ItemRandomAbilitySlotAbility_HEAL_POWER_VALUE ItemRandomAbilitySlotAbility = "heal-power-value"
	ItemRandomAbilitySlotAbility_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP ItemRandomAbilitySlotAbility = "attack-critical-damage-value-equip"
	ItemRandomAbilitySlotAbility_ATTACK_PIERCE_BASE_PERCENT ItemRandomAbilitySlotAbility = "attack-pierce-base-percent"
	ItemRandomAbilitySlotAbility_ABNORMAL_ATTACK_BASE_PERCENT ItemRandomAbilitySlotAbility = "abnormal-attack-base-percent"
	ItemRandomAbilitySlotAbility_ABNORMAL_ATTACK_POWER_VALUE ItemRandomAbilitySlotAbility = "abnormal-attack-power-value"
	ItemRandomAbilitySlotAbility_ABNORMAL_DEFEND_BASE_PERCENT ItemRandomAbilitySlotAbility = "abnormal-defend-base-percent"
	ItemRandomAbilitySlotAbility_HEAL_POWER_BASE_PERCENT ItemRandomAbilitySlotAbility = "heal-power-base-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-1-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-2-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-3-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-4-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-5-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-6-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-7-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-1-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-2-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-3-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-4-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-5-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-6-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "race-type-7-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-1-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-2-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-3-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-4-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-5-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-6-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-7-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-8-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-9-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-10-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-11-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-12-attack-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-1-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-2-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-3-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-4-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-5-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-6-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-7-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-8-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-9-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-10-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-11-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT ItemRandomAbilitySlotAbility = "attribute-type-12-defend-damage-modify-percent"
	ItemRandomAbilitySlotAbility_DEFEND_CRITICAL_DAMAGE_VALUE ItemRandomAbilitySlotAbility = "defend-critical-damage-value"
	ItemRandomAbilitySlotAbility_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP ItemRandomAbilitySlotAbility = "defend-critical-damage-value-equip"
	ItemRandomAbilitySlotAbility_ATTACK_PARRY_PIERCE_PERCENT ItemRandomAbilitySlotAbility = "attack-parry-pierce-percent"
	ItemRandomAbilitySlotAbility_DEFEND_CRITICAL_DAMAGE_PERCENT ItemRandomAbilitySlotAbility = "defend-critical-damage-percent"
	ItemRandomAbilitySlotAbility_JOB_ABILITY_1 ItemRandomAbilitySlotAbility = "job-ability-1"
	ItemRandomAbilitySlotAbility_JOB_ABILITY_2 ItemRandomAbilitySlotAbility = "job-ability-2"
	ItemRandomAbilitySlotAbility_HEAL_POWER_DIFF ItemRandomAbilitySlotAbility = "heal-power-diff"
	ItemRandomAbilitySlotAbility_AOE_DEFEND_BASE_PERCENT ItemRandomAbilitySlotAbility = "aoe-defend-base-percent"
	ItemRandomAbilitySlotAbility_AOE_DEFEND_POWER_VALUE ItemRandomAbilitySlotAbility = "aoe-defend-power-value"
	ItemRandomAbilitySlotAbility_HATE_POWER_EQUIP_VALUE ItemRandomAbilitySlotAbility = "hate-power-equip-value"
	ItemRandomAbilitySlotAbility_ADDITIONAL_EXP_DIFF_BY_KILL ItemRandomAbilitySlotAbility = "additional-exp-diff-by-kill"
	ItemRandomAbilitySlotAbility_ADDITIONAL_EXP_PERCENT_BY_KILL ItemRandomAbilitySlotAbility = "additional-exp-percent-by-kill"
	ItemRandomAbilitySlotAbility_ATTACK_ABNORMAL_HIT_EQUIP_VALUE ItemRandomAbilitySlotAbility = "attack-abnormal-hit-equip-value"
	ItemRandomAbilitySlotAbility_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE ItemRandomAbilitySlotAbility = "defend-abnormal-resistance-equip-value"
)

func (t *ItemRandomAbilitySlotAbility) UnmarshalText(text []byte) error {
	*t = ItemRandomAbilitySlotAbility(string(text))
	return nil
}

