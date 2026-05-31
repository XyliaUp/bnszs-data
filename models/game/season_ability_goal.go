package game

import (
	"bnszs-data/models"
)

// SeasonAbilityGoal 模型
type SeasonAbilityGoal struct {
	models.Record
	Ability  SeasonAbilityGoalAbility `bns:"ability;key:true;max:0;default:none" json:"ability" xml:"ability,attr"`
	Scale    []int8 `bns:"scale;repeat:10;max:100;default:0" json:"scale" xml:"scale,attr"`
	Value    []int32 `bns:"value;repeat:10;max:1000000;default:0" json:"value" xml:"value,attr"`
}

// 指定表名
func (SeasonAbilityGoal) TableName() string {
	return "SeasonAbilityGoalData.xml"
}

// 指定版本
func (SeasonAbilityGoal) TableVersion() string {
	return "0.6"
}


// SeasonAbilityGoalAbility 枚举类型定义
type SeasonAbilityGoalAbility string

const (
	SeasonAbilityGoalAbility_NONE SeasonAbilityGoalAbility = "none"
	SeasonAbilityGoalAbility_ATTACK_POWER_CREATURE_MIN_MAX SeasonAbilityGoalAbility = "attack-power-creature-min-max"
	SeasonAbilityGoalAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX SeasonAbilityGoalAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	SeasonAbilityGoalAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX SeasonAbilityGoalAbility = "pvp-attack-power-creature-min-max"
	SeasonAbilityGoalAbility_ATTACK_HIT_VALUE SeasonAbilityGoalAbility = "attack-hit-value"
	SeasonAbilityGoalAbility_ATTACK_CRITICAL_VALUE SeasonAbilityGoalAbility = "attack-critical-value"
	SeasonAbilityGoalAbility_ATTACK_CRITICAL_DAMAGE_VALUE SeasonAbilityGoalAbility = "attack-critical-damage-value"
	SeasonAbilityGoalAbility_ATTACK_ATTRIBUTE_VALUE SeasonAbilityGoalAbility = "attack-attribute-value"
	SeasonAbilityGoalAbility_ATTACK_PIERCE_VALUE SeasonAbilityGoalAbility = "attack-pierce-value"
	SeasonAbilityGoalAbility_ABNORMAL_ATTACK_POWER_VALUE SeasonAbilityGoalAbility = "abnormal-attack-power-value"
	SeasonAbilityGoalAbility_MAX_HP SeasonAbilityGoalAbility = "max-hp"
	SeasonAbilityGoalAbility_DEFEND_POWER_CREATURE_VALUE SeasonAbilityGoalAbility = "defend-power-creature-value"
	SeasonAbilityGoalAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE SeasonAbilityGoalAbility = "pve-boss-level-npc-defend-power-creature-value"
	SeasonAbilityGoalAbility_PVP_DEFEND_POWER_CREATURE_VALUE SeasonAbilityGoalAbility = "pvp-defend-power-creature-value"
	SeasonAbilityGoalAbility_DEFEND_DODGE_VALUE SeasonAbilityGoalAbility = "defend-dodge-value"
	SeasonAbilityGoalAbility_DEFEND_PARRY_VALUE SeasonAbilityGoalAbility = "defend-parry-value"
	SeasonAbilityGoalAbility_DEFEND_CRITICAL_VALUE SeasonAbilityGoalAbility = "defend-critical-value"
	SeasonAbilityGoalAbility_DEFEND_CRITICAL_DAMAGE_VALUE SeasonAbilityGoalAbility = "defend-critical-damage-value"
	SeasonAbilityGoalAbility_HP_REGEN SeasonAbilityGoalAbility = "hp-regen"
	SeasonAbilityGoalAbility_HEAL_POWER_VALUE SeasonAbilityGoalAbility = "heal-power-value"
	SeasonAbilityGoalAbility_ABNORMAL_DEFEND_POWER_VALUE SeasonAbilityGoalAbility = "abnormal-defend-power-value"
	SeasonAbilityGoalAbility_ATTACK_STIFF_DURATION_VALUE SeasonAbilityGoalAbility = "attack-stiff-duration-value"
	SeasonAbilityGoalAbility_DEFEND_STIFF_DURATION_VALUE SeasonAbilityGoalAbility = "defend-stiff-duration-value"
	SeasonAbilityGoalAbility_ATTACK_CONCENTRATE_VALUE SeasonAbilityGoalAbility = "attack-concentrate-value"
	SeasonAbilityGoalAbility_AOE_DEFEND_POWER_VALUE SeasonAbilityGoalAbility = "aoe-defend-power-value"
	SeasonAbilityGoalAbility_HATE_POWER_CREATURE_VALUE SeasonAbilityGoalAbility = "hate-power-creature-value"
	SeasonAbilityGoalAbility_ATTACK_DAMAGE_MODIFY_DIFF SeasonAbilityGoalAbility = "attack-damage-modify-diff"
	SeasonAbilityGoalAbility_DEFEND_DAMAGE_MODIFY_DIFF SeasonAbilityGoalAbility = "defend-damage-modify-diff"
	SeasonAbilityGoalAbility_ATTACK_ABNORMAL_HIT_VALUE SeasonAbilityGoalAbility = "attack-abnormal-hit-value"
	SeasonAbilityGoalAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE SeasonAbilityGoalAbility = "defend-abnormal-resistance-value"
)

func (t *SeasonAbilityGoalAbility) UnmarshalText(text []byte) error {
	*t = SeasonAbilityGoalAbility(string(text))
	return nil
}

