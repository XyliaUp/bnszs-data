package game

import (
	"bnszs-data/models"
)

// WorldAccountMuseum 模型
type WorldAccountMuseum struct {
	models.Record
	Id                   int16 `bns:"id;key:true;required:true;min:1;max:1000" json:"id" xml:"id,attr"`
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	CollectionCard       []string `bns:"collection-card;repeat:8;max:0" json:"collection-card" xml:"collection-card,attr"`
	CollectionCardCount  []int16 `bns:"collection-card-count;repeat:8;min:-32768;max:32767;default:0" json:"collection-card-count" xml:"collection-card-count,attr"`
	StartTime            string `bns:"start-time;max:0" json:"start-time" xml:"start-time,attr"`
	EndTime              string `bns:"end-time;max:0" json:"end-time" xml:"end-time,attr"`
	CanNotUsed           bool `bns:"can-not-used;max:0;default:n" json:"can-not-used" xml:"can-not-used,attr"`
	Ability              WorldAccountMuseumAbility `bns:"ability;repeat:3;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue         []int32 `bns:"ability-value;repeat:3;max:1000000;default:0" json:"ability-value" xml:"ability-value,attr"`
	AbilityBaseValue     []int32 `bns:"ability-base-value;repeat:3;max:1000000;default:0" json:"ability-base-value" xml:"ability-base-value,attr"`
	CollectionName       string `bns:"collection-name;max:0" json:"collection-name" xml:"collection-name,attr"`
	CollectionCategory   WorldAccountMuseumCollectionCategory `bns:"collection-category;max:0;default:level-1" json:"collection-category" xml:"collection-category,attr"`
}

// 指定表名
func (WorldAccountMuseum) TableName() string {
	return "WorldAccountMuseumData.xml"
}

// 指定版本
func (WorldAccountMuseum) TableVersion() string {
	return "2.0"
}


// WorldAccountMuseumAbility 枚举类型定义
type WorldAccountMuseumAbility string

const (
	WorldAccountMuseumAbility_NONE WorldAccountMuseumAbility = "none"
	WorldAccountMuseumAbility_ATTACK_POWER_CREATURE_MIN_MAX WorldAccountMuseumAbility = "attack-power-creature-min-max"
	WorldAccountMuseumAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX WorldAccountMuseumAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	WorldAccountMuseumAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX WorldAccountMuseumAbility = "pvp-attack-power-creature-min-max"
	WorldAccountMuseumAbility_ATTACK_HIT_VALUE WorldAccountMuseumAbility = "attack-hit-value"
	WorldAccountMuseumAbility_ATTACK_CRITICAL_VALUE WorldAccountMuseumAbility = "attack-critical-value"
	WorldAccountMuseumAbility_ATTACK_CRITICAL_DAMAGE_VALUE WorldAccountMuseumAbility = "attack-critical-damage-value"
	WorldAccountMuseumAbility_ATTACK_ATTRIBUTE_VALUE WorldAccountMuseumAbility = "attack-attribute-value"
	WorldAccountMuseumAbility_ATTACK_PIERCE_VALUE WorldAccountMuseumAbility = "attack-pierce-value"
	WorldAccountMuseumAbility_ABNORMAL_ATTACK_POWER_VALUE WorldAccountMuseumAbility = "abnormal-attack-power-value"
	WorldAccountMuseumAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-1-attack-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-2-attack-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-3-attack-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-4-attack-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-5-attack-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-6-attack-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-7-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-1-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-2-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-3-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-4-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-5-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-6-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-7-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-8-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-9-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-10-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-11-attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-12-attack-damage-modify-percent"
	WorldAccountMuseumAbility_MAX_HP WorldAccountMuseumAbility = "max-hp"
	WorldAccountMuseumAbility_DEFEND_POWER_CREATURE_VALUE WorldAccountMuseumAbility = "defend-power-creature-value"
	WorldAccountMuseumAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE WorldAccountMuseumAbility = "pve-boss-level-npc-defend-power-creature-value"
	WorldAccountMuseumAbility_PVP_DEFEND_POWER_CREATURE_VALUE WorldAccountMuseumAbility = "pvp-defend-power-creature-value"
	WorldAccountMuseumAbility_DEFEND_DODGE_VALUE WorldAccountMuseumAbility = "defend-dodge-value"
	WorldAccountMuseumAbility_DEFEND_PARRY_VALUE WorldAccountMuseumAbility = "defend-parry-value"
	WorldAccountMuseumAbility_DEFEND_CRITICAL_VALUE WorldAccountMuseumAbility = "defend-critical-value"
	WorldAccountMuseumAbility_HP_REGEN WorldAccountMuseumAbility = "hp-regen"
	WorldAccountMuseumAbility_HEAL_POWER_VALUE WorldAccountMuseumAbility = "heal-power-value"
	WorldAccountMuseumAbility_ABNORMAL_DEFEND_POWER_VALUE WorldAccountMuseumAbility = "abnormal-defend-power-value"
	WorldAccountMuseumAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-1-defend-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-2-defend-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-3-defend-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-4-defend-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-5-defend-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-6-defend-damage-modify-percent"
	WorldAccountMuseumAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "race-type-7-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-1-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-2-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-3-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-4-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-5-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-6-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-7-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-8-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-9-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-10-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-11-defend-damage-modify-percent"
	WorldAccountMuseumAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attribute-type-12-defend-damage-modify-percent"
	WorldAccountMuseumAbility_R_ATTACK_STIFF_DURATION_VALUE WorldAccountMuseumAbility = "r-attack-stiff-duration-value"
	WorldAccountMuseumAbility_R_DEFEND_STIFF_DURATION_VALUE WorldAccountMuseumAbility = "r-defend-stiff-duration-value"
	WorldAccountMuseumAbility_R_ATTACK_CONCENTRATE_VALUE WorldAccountMuseumAbility = "r-attack-concentrate-value"
	WorldAccountMuseumAbility_R_AOE_DEFEND_POWER_VALUE WorldAccountMuseumAbility = "r-aoe-defend-power-value"
	WorldAccountMuseumAbility_R_DEFEND_STRENGTH_CREATURE_VALUE WorldAccountMuseumAbility = "r-defend-strength-creature-value"
	WorldAccountMuseumAbility_R_ATTACK_PRECISE_CREATURE_VALUE WorldAccountMuseumAbility = "r-attack-precise-creature-value"
	WorldAccountMuseumAbility_R_ATTACK_AOE_PIERCE_VALUE WorldAccountMuseumAbility = "r-attack-aoe-pierce-value"
	WorldAccountMuseumAbility_R_ATTACK_ABNORMAL_HIT_VALUE WorldAccountMuseumAbility = "r-attack-abnormal-hit-value"
	WorldAccountMuseumAbility_R_DEFEND_ABNORMAL_DODGE_VALUE WorldAccountMuseumAbility = "r-defend-abnormal-dodge-value"
	WorldAccountMuseumAbility_R_SUPPORT_POWER_VALUE WorldAccountMuseumAbility = "r-support-power-value"
	WorldAccountMuseumAbility_DEFEND_CRITICAL_DAMAGE_VALUE WorldAccountMuseumAbility = "defend-critical-damage-value"
	WorldAccountMuseumAbility_ATTACK_ATTRIBUTE_BASE_PERCENT WorldAccountMuseumAbility = "attack-attribute-base-percent"
	WorldAccountMuseumAbility_ATTACK_CRITICAL_DAMAGE_PERCENT WorldAccountMuseumAbility = "attack-critical-damage-percent"
	WorldAccountMuseumAbility_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountMuseumAbility = "attack-damage-modify-percent"
	WorldAccountMuseumAbility_ATTACK_CRITICAL_BASE_PERCENT WorldAccountMuseumAbility = "attack-critical-base-percent"
	WorldAccountMuseumAbility_ATTACK_ABNORMAL_HIT_VALUE WorldAccountMuseumAbility = "attack-abnormal-hit-value"
	WorldAccountMuseumAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE WorldAccountMuseumAbility = "defend-abnormal-resistance-value"
)

func (t *WorldAccountMuseumAbility) UnmarshalText(text []byte) error {
	*t = WorldAccountMuseumAbility(string(text))
	return nil
}


// WorldAccountMuseumCollectionCategory 枚举类型定义
type WorldAccountMuseumCollectionCategory string

const (
	WorldAccountMuseumCollectionCategory_LEVEL_1 WorldAccountMuseumCollectionCategory = "level-1"
	WorldAccountMuseumCollectionCategory_LEVEL_2 WorldAccountMuseumCollectionCategory = "level-2"
	WorldAccountMuseumCollectionCategory_LEVEL_3 WorldAccountMuseumCollectionCategory = "level-3"
	WorldAccountMuseumCollectionCategory_LEVEL_4 WorldAccountMuseumCollectionCategory = "level-4"
	WorldAccountMuseumCollectionCategory_EVENT WorldAccountMuseumCollectionCategory = "event"
	WorldAccountMuseumCollectionCategory_FAVORITE WorldAccountMuseumCollectionCategory = "favorite"
)

func (t *WorldAccountMuseumCollectionCategory) UnmarshalText(text []byte) error {
	*t = WorldAccountMuseumCollectionCategory(string(text))
	return nil
}

