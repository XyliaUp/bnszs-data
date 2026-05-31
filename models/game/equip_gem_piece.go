package game

import (
	"bnszs-data/models"
)

// EquipGemPiece 模型
type EquipGemPiece struct {
	models.Record
	Id           int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ItemAbility  EquipGemPieceItemAbility `bns:"item-ability;required:true;max:0" json:"item-ability" xml:"item-ability,attr"`
	Value        int16 `bns:"value;max:30000;default:0" json:"value" xml:"value,attr"`
}

// 指定表名
func (EquipGemPiece) TableName() string {
	return "EquipGemPieceData.xml"
}

// 指定版本
func (EquipGemPiece) TableVersion() string {
	return "0.2"
}


// EquipGemPieceItemAbility 枚举类型定义
type EquipGemPieceItemAbility string

const (
	EquipGemPieceItemAbility_NONE EquipGemPieceItemAbility = "none"
	EquipGemPieceItemAbility_ATTACK_POWER_EQUIP_MIN_AND_MAX EquipGemPieceItemAbility = "attack-power-equip-min-and-max"
	EquipGemPieceItemAbility_DEFEND_POWER_EQUIP_VALUE EquipGemPieceItemAbility = "defend-power-equip-value"
	EquipGemPieceItemAbility_DEFEND_RESIST_POWER_EQUIP_VALUE EquipGemPieceItemAbility = "defend-resist-power-equip-value"
	EquipGemPieceItemAbility_ATTACK_HIT_BASE_PERCENT EquipGemPieceItemAbility = "attack-hit-base-percent"
	EquipGemPieceItemAbility_ATTACK_HIT_VALUE EquipGemPieceItemAbility = "attack-hit-value"
	EquipGemPieceItemAbility_ATTACK_CRITICAL_BASE_PERCENT EquipGemPieceItemAbility = "attack-critical-base-percent"
	EquipGemPieceItemAbility_ATTACK_CRITICAL_VALUE EquipGemPieceItemAbility = "attack-critical-value"
	EquipGemPieceItemAbility_DEFEND_CRITICAL_BASE_PERCENT EquipGemPieceItemAbility = "defend-critical-base-percent"
	EquipGemPieceItemAbility_DEFEND_CRITICAL_VALUE EquipGemPieceItemAbility = "defend-critical-value"
	EquipGemPieceItemAbility_DEFEND_DODGE_BASE_PERCENT EquipGemPieceItemAbility = "defend-dodge-base-percent"
	EquipGemPieceItemAbility_DEFEND_DODGE_VALUE EquipGemPieceItemAbility = "defend-dodge-value"
	EquipGemPieceItemAbility_DEFEND_PARRY_BASE_PERCENT EquipGemPieceItemAbility = "defend-parry-base-percent"
	EquipGemPieceItemAbility_DEFEND_PARRY_VALUE EquipGemPieceItemAbility = "defend-parry-value"
	EquipGemPieceItemAbility_ATTACK_STIFF_DURATION_BASE_PERCENT EquipGemPieceItemAbility = "attack-stiff-duration-base-percent"
	EquipGemPieceItemAbility_ATTACK_STIFF_DURATION_VALUE EquipGemPieceItemAbility = "attack-stiff-duration-value"
	EquipGemPieceItemAbility_DEFEND_STIFF_DURATION_BASE_PERCENT EquipGemPieceItemAbility = "defend-stiff-duration-base-percent"
	EquipGemPieceItemAbility_DEFEND_STIFF_DURATION_VALUE EquipGemPieceItemAbility = "defend-stiff-duration-value"
	EquipGemPieceItemAbility_CAST_DURATION_BASE_PERCENT EquipGemPieceItemAbility = "cast-duration-base-percent"
	EquipGemPieceItemAbility_CAST_DURATION_VALUE EquipGemPieceItemAbility = "cast-duration-value"
	EquipGemPieceItemAbility_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT EquipGemPieceItemAbility = "defend-physical-damage-reduce-percent"
	EquipGemPieceItemAbility_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT EquipGemPieceItemAbility = "defend-force-damage-reduce-percent"
	EquipGemPieceItemAbility_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTACK_DAMAGE_MODIFY_DIFF EquipGemPieceItemAbility = "attack-damage-modify-diff"
	EquipGemPieceItemAbility_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "defend-damage-modify-percent"
	EquipGemPieceItemAbility_DEFEND_DAMAGE_MODIFY_DIFF EquipGemPieceItemAbility = "defend-damage-modify-diff"
	EquipGemPieceItemAbility_MAX_HP EquipGemPieceItemAbility = "max-hp"
	EquipGemPieceItemAbility_HP_REGEN EquipGemPieceItemAbility = "hp-regen"
	EquipGemPieceItemAbility_HP_REGEN_COMBAT EquipGemPieceItemAbility = "hp-regen-combat"
	EquipGemPieceItemAbility_ATTACK_PIERCE_VALUE EquipGemPieceItemAbility = "attack-pierce-value"
	EquipGemPieceItemAbility_ATTACK_CONCENTRATE_VALUE EquipGemPieceItemAbility = "attack-concentrate-value"
	EquipGemPieceItemAbility_DEFEND_PERFECT_PARRY_REDUCE_PERCENT EquipGemPieceItemAbility = "defend-perfect-parry-reduce-percent"
	EquipGemPieceItemAbility_DEFEND_COUNTER_REDUCE_PERCENT EquipGemPieceItemAbility = "defend-counter-reduce-percent"
	EquipGemPieceItemAbility_ATTACK_CRITICAL_DAMAGE_PERCENT EquipGemPieceItemAbility = "attack-critical-damage-percent"
	EquipGemPieceItemAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN_AND_MAX EquipGemPieceItemAbility = "pve-boss-level-npc-attack-power-equip-min-and-max"
	EquipGemPieceItemAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE EquipGemPieceItemAbility = "pve-boss-level-npc-defend-power-equip-value"
	EquipGemPieceItemAbility_PVP_ATTACK_POWER_EQUIP_MIN_AND_MAX EquipGemPieceItemAbility = "pvp-attack-power-equip-min-and-max"
	EquipGemPieceItemAbility_PVP_DEFEND_POWER_EQUIP_VALUE EquipGemPieceItemAbility = "pvp-defend-power-equip-value"
	EquipGemPieceItemAbility_ATTACK_CRITICAL_DAMAGE_VALUE EquipGemPieceItemAbility = "attack-critical-damage-value"
	EquipGemPieceItemAbility_MAX_GUARD_GAUGE EquipGemPieceItemAbility = "max-guard-gauge"
	EquipGemPieceItemAbility_ATTACK_ATTRIBUTE_VALUE EquipGemPieceItemAbility = "attack-attribute-value"
	EquipGemPieceItemAbility_R_ATTACK_STIFF_DURATION_EQUIP_VALUE EquipGemPieceItemAbility = "r-attack-stiff-duration-equip-value"
	EquipGemPieceItemAbility_R_DEFEND_STIFF_DURATION_EQUIP_VALUE EquipGemPieceItemAbility = "r-defend-stiff-duration-equip-value"
	EquipGemPieceItemAbility_R_AOE_DEFEND_POWER_VALUE_EQUIP EquipGemPieceItemAbility = "r-aoe-defend-power-value-equip"
	EquipGemPieceItemAbility_R_HEAL_POWER_EQUIP_VALUE EquipGemPieceItemAbility = "r-heal-power-equip-value"
	EquipGemPieceItemAbility_R_DEFEND_STRENGTH_EQUIP_VALUE EquipGemPieceItemAbility = "r-defend-strength-equip-value"
	EquipGemPieceItemAbility_R_ATTACK_PRECISE_EQUIP_VALUE EquipGemPieceItemAbility = "r-attack-precise-equip-value"
	EquipGemPieceItemAbility_R_ATTACK_AOE_PIERCE_VALUE_EQUIP EquipGemPieceItemAbility = "r-attack-aoe-pierce-value-equip"
	EquipGemPieceItemAbility_R_ATTACK_ABNORMAL_HIT_EQUIP_VALUE EquipGemPieceItemAbility = "r-attack-abnormal-hit-equip-value"
	EquipGemPieceItemAbility_R_DEFEND_ABNORMAL_DODGE_EQUIP_VALUE EquipGemPieceItemAbility = "r-defend-abnormal-dodge-equip-value"
	EquipGemPieceItemAbility_R_SUPPORT_POWER_EQUIP_VALUE EquipGemPieceItemAbility = "r-support-power-equip-value"
	EquipGemPieceItemAbility_R_HYPERMOVE_POWER_EQUIP_VALUE EquipGemPieceItemAbility = "r-hypermove-power-equip-value"
	EquipGemPieceItemAbility_ATTACK_ATTRIBUTE_BASE_PERCENT EquipGemPieceItemAbility = "attack-attribute-base-percent"
	EquipGemPieceItemAbility_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT EquipGemPieceItemAbility = "defend-difficulty-type-damage-reduce-percent"
	EquipGemPieceItemAbility_ATTACK_ATTRIBUTE_VALUE_EQUIP EquipGemPieceItemAbility = "attack-attribute-value-equip"
	EquipGemPieceItemAbility_ABNORMAL_ATTACK_POWER_VALUE_EQUIP EquipGemPieceItemAbility = "abnormal-attack-power-value-equip"
	EquipGemPieceItemAbility_ABNORMAL_DEFEND_POWER_VALUE EquipGemPieceItemAbility = "abnormal-defend-power-value"
	EquipGemPieceItemAbility_HEAL_POWER_VALUE EquipGemPieceItemAbility = "heal-power-value"
	EquipGemPieceItemAbility_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP EquipGemPieceItemAbility = "attack-critical-damage-value-equip"
	EquipGemPieceItemAbility_ATTACK_PIERCE_BASE_PERCENT EquipGemPieceItemAbility = "attack-pierce-base-percent"
	EquipGemPieceItemAbility_ABNORMAL_ATTACK_BASE_PERCENT EquipGemPieceItemAbility = "abnormal-attack-base-percent"
	EquipGemPieceItemAbility_ABNORMAL_ATTACK_POWER_VALUE EquipGemPieceItemAbility = "abnormal-attack-power-value"
	EquipGemPieceItemAbility_ABNORMAL_DEFEND_BASE_PERCENT EquipGemPieceItemAbility = "abnormal-defend-base-percent"
	EquipGemPieceItemAbility_HEAL_POWER_BASE_PERCENT EquipGemPieceItemAbility = "heal-power-base-percent"
	EquipGemPieceItemAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-1-attack-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-2-attack-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-3-attack-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-4-attack-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-5-attack-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-6-attack-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-7-attack-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-1-defend-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-2-defend-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-3-defend-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-4-defend-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-5-defend-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-6-defend-damage-modify-percent"
	EquipGemPieceItemAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "race-type-7-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-1-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-2-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-3-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-4-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-5-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-6-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-7-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-8-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-9-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-10-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-11-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-12-attack-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-1-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-2-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-3-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-4-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-5-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-6-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-7-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-8-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-9-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-10-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-11-defend-damage-modify-percent"
	EquipGemPieceItemAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT EquipGemPieceItemAbility = "attribute-type-12-defend-damage-modify-percent"
	EquipGemPieceItemAbility_DEFEND_CRITICAL_DAMAGE_VALUE EquipGemPieceItemAbility = "defend-critical-damage-value"
	EquipGemPieceItemAbility_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP EquipGemPieceItemAbility = "defend-critical-damage-value-equip"
	EquipGemPieceItemAbility_ATTACK_PARRY_PIERCE_PERCENT EquipGemPieceItemAbility = "attack-parry-pierce-percent"
	EquipGemPieceItemAbility_DEFEND_CRITICAL_DAMAGE_PERCENT EquipGemPieceItemAbility = "defend-critical-damage-percent"
	EquipGemPieceItemAbility_JOB_ABILITY_1 EquipGemPieceItemAbility = "job-ability-1"
	EquipGemPieceItemAbility_JOB_ABILITY_2 EquipGemPieceItemAbility = "job-ability-2"
	EquipGemPieceItemAbility_HEAL_POWER_DIFF EquipGemPieceItemAbility = "heal-power-diff"
	EquipGemPieceItemAbility_AOE_DEFEND_BASE_PERCENT EquipGemPieceItemAbility = "aoe-defend-base-percent"
	EquipGemPieceItemAbility_AOE_DEFEND_POWER_VALUE EquipGemPieceItemAbility = "aoe-defend-power-value"
	EquipGemPieceItemAbility_HATE_POWER_EQUIP_VALUE EquipGemPieceItemAbility = "hate-power-equip-value"
	EquipGemPieceItemAbility_ADDITIONAL_EXP_DIFF_BY_KILL EquipGemPieceItemAbility = "additional-exp-diff-by-kill"
	EquipGemPieceItemAbility_ADDITIONAL_EXP_PERCENT_BY_KILL EquipGemPieceItemAbility = "additional-exp-percent-by-kill"
	EquipGemPieceItemAbility_ATTACK_ABNORMAL_HIT_EQUIP_VALUE EquipGemPieceItemAbility = "attack-abnormal-hit-equip-value"
	EquipGemPieceItemAbility_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE EquipGemPieceItemAbility = "defend-abnormal-resistance-equip-value"
)

func (t *EquipGemPieceItemAbility) UnmarshalText(text []byte) error {
	*t = EquipGemPieceItemAbility(string(text))
	return nil
}

