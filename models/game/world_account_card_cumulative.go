package game

import (
	"bnszs-data/models"
)

// WorldAccountCardCumulative 模型
type WorldAccountCardCumulative struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	CumulativeStep    int16 `bns:"cumulative-step;key:true;required:true;min:1;max:32767" json:"cumulative-step" xml:"cumulative-step,attr"`
	CumulativeCount   int16 `bns:"cumulative-count;min:-32768;max:32767;default:1" json:"cumulative-count" xml:"cumulative-count,attr"`
	Ability           WorldAccountCardCumulativeAbility `bns:"ability;repeat:7;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityBaseValue  []int32 `bns:"ability-base-value;repeat:7;max:1000000;default:0" json:"ability-base-value" xml:"ability-base-value,attr"`
}

// 指定表名
func (WorldAccountCardCumulative) TableName() string {
	return "WorldAccountCardCumulativeData.xml"
}

// 指定版本
func (WorldAccountCardCumulative) TableVersion() string {
	return "2.0"
}


// WorldAccountCardCumulativeAbility 枚举类型定义
type WorldAccountCardCumulativeAbility string

const (
	WorldAccountCardCumulativeAbility_NONE WorldAccountCardCumulativeAbility = "none"
	WorldAccountCardCumulativeAbility_ATTACK_POWER_CREATURE_MIN_MAX WorldAccountCardCumulativeAbility = "attack-power-creature-min-max"
	WorldAccountCardCumulativeAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX WorldAccountCardCumulativeAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	WorldAccountCardCumulativeAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX WorldAccountCardCumulativeAbility = "pvp-attack-power-creature-min-max"
	WorldAccountCardCumulativeAbility_ATTACK_HIT_VALUE WorldAccountCardCumulativeAbility = "attack-hit-value"
	WorldAccountCardCumulativeAbility_ATTACK_CRITICAL_VALUE WorldAccountCardCumulativeAbility = "attack-critical-value"
	WorldAccountCardCumulativeAbility_ATTACK_CRITICAL_DAMAGE_VALUE WorldAccountCardCumulativeAbility = "attack-critical-damage-value"
	WorldAccountCardCumulativeAbility_ATTACK_ATTRIBUTE_VALUE WorldAccountCardCumulativeAbility = "attack-attribute-value"
	WorldAccountCardCumulativeAbility_ATTACK_PIERCE_VALUE WorldAccountCardCumulativeAbility = "attack-pierce-value"
	WorldAccountCardCumulativeAbility_ABNORMAL_ATTACK_POWER_VALUE WorldAccountCardCumulativeAbility = "abnormal-attack-power-value"
	WorldAccountCardCumulativeAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-1-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-2-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-3-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-4-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-5-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-6-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-7-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-1-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-2-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-3-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-4-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-5-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-6-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-7-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-8-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-9-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-10-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-11-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-12-attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_MAX_HP WorldAccountCardCumulativeAbility = "max-hp"
	WorldAccountCardCumulativeAbility_DEFEND_POWER_CREATURE_VALUE WorldAccountCardCumulativeAbility = "defend-power-creature-value"
	WorldAccountCardCumulativeAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE WorldAccountCardCumulativeAbility = "pve-boss-level-npc-defend-power-creature-value"
	WorldAccountCardCumulativeAbility_PVP_DEFEND_POWER_CREATURE_VALUE WorldAccountCardCumulativeAbility = "pvp-defend-power-creature-value"
	WorldAccountCardCumulativeAbility_DEFEND_DODGE_VALUE WorldAccountCardCumulativeAbility = "defend-dodge-value"
	WorldAccountCardCumulativeAbility_DEFEND_PARRY_VALUE WorldAccountCardCumulativeAbility = "defend-parry-value"
	WorldAccountCardCumulativeAbility_DEFEND_CRITICAL_VALUE WorldAccountCardCumulativeAbility = "defend-critical-value"
	WorldAccountCardCumulativeAbility_HP_REGEN WorldAccountCardCumulativeAbility = "hp-regen"
	WorldAccountCardCumulativeAbility_HEAL_POWER_VALUE WorldAccountCardCumulativeAbility = "heal-power-value"
	WorldAccountCardCumulativeAbility_ABNORMAL_DEFEND_POWER_VALUE WorldAccountCardCumulativeAbility = "abnormal-defend-power-value"
	WorldAccountCardCumulativeAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-1-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-2-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-3-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-4-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-5-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-6-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "race-type-7-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-1-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-2-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-3-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-4-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-5-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-6-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-7-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-8-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-9-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-10-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-11-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attribute-type-12-defend-damage-modify-percent"
	WorldAccountCardCumulativeAbility_R_ATTACK_STIFF_DURATION_VALUE WorldAccountCardCumulativeAbility = "r-attack-stiff-duration-value"
	WorldAccountCardCumulativeAbility_R_DEFEND_STIFF_DURATION_VALUE WorldAccountCardCumulativeAbility = "r-defend-stiff-duration-value"
	WorldAccountCardCumulativeAbility_R_ATTACK_CONCENTRATE_VALUE WorldAccountCardCumulativeAbility = "r-attack-concentrate-value"
	WorldAccountCardCumulativeAbility_R_AOE_DEFEND_POWER_VALUE WorldAccountCardCumulativeAbility = "r-aoe-defend-power-value"
	WorldAccountCardCumulativeAbility_R_DEFEND_STRENGTH_CREATURE_VALUE WorldAccountCardCumulativeAbility = "r-defend-strength-creature-value"
	WorldAccountCardCumulativeAbility_R_ATTACK_PRECISE_CREATURE_VALUE WorldAccountCardCumulativeAbility = "r-attack-precise-creature-value"
	WorldAccountCardCumulativeAbility_R_ATTACK_AOE_PIERCE_VALUE WorldAccountCardCumulativeAbility = "r-attack-aoe-pierce-value"
	WorldAccountCardCumulativeAbility_R_ATTACK_ABNORMAL_HIT_VALUE WorldAccountCardCumulativeAbility = "r-attack-abnormal-hit-value"
	WorldAccountCardCumulativeAbility_R_DEFEND_ABNORMAL_DODGE_VALUE WorldAccountCardCumulativeAbility = "r-defend-abnormal-dodge-value"
	WorldAccountCardCumulativeAbility_R_SUPPORT_POWER_VALUE WorldAccountCardCumulativeAbility = "r-support-power-value"
	WorldAccountCardCumulativeAbility_DEFEND_CRITICAL_DAMAGE_VALUE WorldAccountCardCumulativeAbility = "defend-critical-damage-value"
	WorldAccountCardCumulativeAbility_ATTACK_ATTRIBUTE_BASE_PERCENT WorldAccountCardCumulativeAbility = "attack-attribute-base-percent"
	WorldAccountCardCumulativeAbility_ATTACK_CRITICAL_DAMAGE_PERCENT WorldAccountCardCumulativeAbility = "attack-critical-damage-percent"
	WorldAccountCardCumulativeAbility_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCumulativeAbility = "attack-damage-modify-percent"
	WorldAccountCardCumulativeAbility_ATTACK_CRITICAL_BASE_PERCENT WorldAccountCardCumulativeAbility = "attack-critical-base-percent"
	WorldAccountCardCumulativeAbility_ATTACK_ABNORMAL_HIT_VALUE WorldAccountCardCumulativeAbility = "attack-abnormal-hit-value"
	WorldAccountCardCumulativeAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE WorldAccountCardCumulativeAbility = "defend-abnormal-resistance-value"
)

func (t *WorldAccountCardCumulativeAbility) UnmarshalText(text []byte) error {
	*t = WorldAccountCardCumulativeAbility(string(text))
	return nil
}

