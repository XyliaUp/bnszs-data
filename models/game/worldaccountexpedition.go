package game

import (
	"bnszs-data/models"
)

// Worldaccountexpedition 模型
type Worldaccountexpedition struct {
	models.Record
	Group             int16 `bns:"group;key:true;required:true;min:1;max:10000" json:"group" xml:"group,attr"`
	Level             int8 `bns:"level;key:true;required:true;min:1;max:100" json:"level" xml:"level,attr"`
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Deprecated        bool `bns:"deprecated;max:0;default:n" json:"deprecated" xml:"deprecated,attr"`
	ExpeditionType    WorldaccountexpeditionExpeditionType `bns:"expedition-type;max:0;default:none" json:"expedition-type" xml:"expedition-type,attr"`
	Target            []string `bns:"target;repeat:60;max:0" json:"target" xml:"target,attr"`
	Count             []int16 `bns:"count;repeat:60;max:32767;default:0" json:"count" xml:"count,attr"`
	Condition         WorldaccountexpeditionCondition `bns:"condition;max:0;default:and" json:"condition" xml:"condition,attr"`
	Ability           WorldaccountexpeditionAbility `bns:"ability;repeat:5;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue      []int32 `bns:"ability-value;repeat:5;max:1000000;default:0" json:"ability-value" xml:"ability-value,attr"`
	AbilityBaseValue  []int32 `bns:"ability-base-value;repeat:5;max:1000000;default:0" json:"ability-base-value" xml:"ability-base-value,attr"`
	Boss              bool `bns:"boss;max:0;default:n" json:"boss" xml:"boss,attr"`
	MapGroup1         string `bns:"map-group-1;max:0" json:"map-group-1" xml:"map-group-1,attr"`
	Name              string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Description       string `bns:"description;max:0" json:"description" xml:"description,attr"`
	Story             string `bns:"story;max:0" json:"story" xml:"story,attr"`
	BossImage         string `bns:"boss-image;max:256" json:"boss-image" xml:"boss-image,attr"`
	TargetIcon        []models.Icon `bns:"target-icon;repeat:5;max:32767" json:"target-icon" xml:"target-icon,attr"`
	TargetDesc        []string `bns:"target-desc;repeat:5;max:0" json:"target-desc" xml:"target-desc,attr"`
}

// 指定表名
func (Worldaccountexpedition) TableName() string {
	return "WorldaccountexpeditionData.xml"
}

// 指定版本
func (Worldaccountexpedition) TableVersion() string {
	return "5.1"
}


// WorldaccountexpeditionExpeditionType 枚举类型定义
type WorldaccountexpeditionExpeditionType string

const (
	WorldaccountexpeditionExpeditionType_NONE WorldaccountexpeditionExpeditionType = "none"
	WorldaccountexpeditionExpeditionType_COLLECTION WorldaccountexpeditionExpeditionType = "collection"
	WorldaccountexpeditionExpeditionType_CARD WorldaccountexpeditionExpeditionType = "card"
	WorldaccountexpeditionExpeditionType_MONSTER WorldaccountexpeditionExpeditionType = "monster"
	WorldaccountexpeditionExpeditionType_STORY WorldaccountexpeditionExpeditionType = "story"
	WorldaccountexpeditionExpeditionType_VIEW_POINT WorldaccountexpeditionExpeditionType = "view-point"
)

func (t *WorldaccountexpeditionExpeditionType) UnmarshalText(text []byte) error {
	*t = WorldaccountexpeditionExpeditionType(string(text))
	return nil
}


// WorldaccountexpeditionCondition 枚举类型定义
type WorldaccountexpeditionCondition string

const (
	WorldaccountexpeditionCondition_AND WorldaccountexpeditionCondition = "and"
	WorldaccountexpeditionCondition_OR WorldaccountexpeditionCondition = "or"
)

func (t *WorldaccountexpeditionCondition) UnmarshalText(text []byte) error {
	*t = WorldaccountexpeditionCondition(string(text))
	return nil
}


// WorldaccountexpeditionAbility 枚举类型定义
type WorldaccountexpeditionAbility string

const (
	WorldaccountexpeditionAbility_NONE WorldaccountexpeditionAbility = "none"
	WorldaccountexpeditionAbility_ATTACK_POWER_CREATURE_MIN_MAX WorldaccountexpeditionAbility = "attack-power-creature-min-max"
	WorldaccountexpeditionAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX WorldaccountexpeditionAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	WorldaccountexpeditionAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX WorldaccountexpeditionAbility = "pvp-attack-power-creature-min-max"
	WorldaccountexpeditionAbility_ATTACK_HIT_VALUE WorldaccountexpeditionAbility = "attack-hit-value"
	WorldaccountexpeditionAbility_ATTACK_CRITICAL_VALUE WorldaccountexpeditionAbility = "attack-critical-value"
	WorldaccountexpeditionAbility_ATTACK_CRITICAL_DAMAGE_VALUE WorldaccountexpeditionAbility = "attack-critical-damage-value"
	WorldaccountexpeditionAbility_ATTACK_ATTRIBUTE_VALUE WorldaccountexpeditionAbility = "attack-attribute-value"
	WorldaccountexpeditionAbility_ATTACK_PIERCE_VALUE WorldaccountexpeditionAbility = "attack-pierce-value"
	WorldaccountexpeditionAbility_ABNORMAL_ATTACK_POWER_VALUE WorldaccountexpeditionAbility = "abnormal-attack-power-value"
	WorldaccountexpeditionAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-1-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-2-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-3-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-4-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-5-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-6-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-7-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-1-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-2-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-3-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-4-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-5-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-6-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-7-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-8-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-9-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-10-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-11-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-12-attack-damage-modify-percent"
	WorldaccountexpeditionAbility_MAX_HP WorldaccountexpeditionAbility = "max-hp"
	WorldaccountexpeditionAbility_DEFEND_POWER_CREATURE_VALUE WorldaccountexpeditionAbility = "defend-power-creature-value"
	WorldaccountexpeditionAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE WorldaccountexpeditionAbility = "pve-boss-level-npc-defend-power-creature-value"
	WorldaccountexpeditionAbility_PVP_DEFEND_POWER_CREATURE_VALUE WorldaccountexpeditionAbility = "pvp-defend-power-creature-value"
	WorldaccountexpeditionAbility_DEFEND_DODGE_VALUE WorldaccountexpeditionAbility = "defend-dodge-value"
	WorldaccountexpeditionAbility_DEFEND_PARRY_VALUE WorldaccountexpeditionAbility = "defend-parry-value"
	WorldaccountexpeditionAbility_DEFEND_CRITICAL_VALUE WorldaccountexpeditionAbility = "defend-critical-value"
	WorldaccountexpeditionAbility_HP_REGEN WorldaccountexpeditionAbility = "hp-regen"
	WorldaccountexpeditionAbility_HEAL_POWER_VALUE WorldaccountexpeditionAbility = "heal-power-value"
	WorldaccountexpeditionAbility_ABNORMAL_DEFEND_POWER_VALUE WorldaccountexpeditionAbility = "abnormal-defend-power-value"
	WorldaccountexpeditionAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-1-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-2-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-3-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-4-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-5-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-6-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "race-type-7-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-1-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-2-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-3-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-4-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-5-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-6-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-7-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-8-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-9-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-10-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-11-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attribute-type-12-defend-damage-modify-percent"
	WorldaccountexpeditionAbility_R_ATTACK_STIFF_DURATION_VALUE WorldaccountexpeditionAbility = "r-attack-stiff-duration-value"
	WorldaccountexpeditionAbility_R_DEFEND_STIFF_DURATION_VALUE WorldaccountexpeditionAbility = "r-defend-stiff-duration-value"
	WorldaccountexpeditionAbility_R_ATTACK_CONCENTRATE_VALUE WorldaccountexpeditionAbility = "r-attack-concentrate-value"
	WorldaccountexpeditionAbility_R_AOE_DEFEND_POWER_VALUE WorldaccountexpeditionAbility = "r-aoe-defend-power-value"
	WorldaccountexpeditionAbility_R_DEFEND_STRENGTH_CREATURE_VALUE WorldaccountexpeditionAbility = "r-defend-strength-creature-value"
	WorldaccountexpeditionAbility_R_ATTACK_PRECISE_CREATURE_VALUE WorldaccountexpeditionAbility = "r-attack-precise-creature-value"
	WorldaccountexpeditionAbility_R_ATTACK_AOE_PIERCE_VALUE WorldaccountexpeditionAbility = "r-attack-aoe-pierce-value"
	WorldaccountexpeditionAbility_R_ATTACK_ABNORMAL_HIT_VALUE WorldaccountexpeditionAbility = "r-attack-abnormal-hit-value"
	WorldaccountexpeditionAbility_R_DEFEND_ABNORMAL_DODGE_VALUE WorldaccountexpeditionAbility = "r-defend-abnormal-dodge-value"
	WorldaccountexpeditionAbility_R_SUPPORT_POWER_VALUE WorldaccountexpeditionAbility = "r-support-power-value"
	WorldaccountexpeditionAbility_DEFEND_CRITICAL_DAMAGE_VALUE WorldaccountexpeditionAbility = "defend-critical-damage-value"
	WorldaccountexpeditionAbility_ATTACK_ATTRIBUTE_BASE_PERCENT WorldaccountexpeditionAbility = "attack-attribute-base-percent"
	WorldaccountexpeditionAbility_ATTACK_CRITICAL_DAMAGE_PERCENT WorldaccountexpeditionAbility = "attack-critical-damage-percent"
	WorldaccountexpeditionAbility_ATTACK_DAMAGE_MODIFY_PERCENT WorldaccountexpeditionAbility = "attack-damage-modify-percent"
	WorldaccountexpeditionAbility_ATTACK_CRITICAL_BASE_PERCENT WorldaccountexpeditionAbility = "attack-critical-base-percent"
	WorldaccountexpeditionAbility_ATTACK_ABNORMAL_HIT_VALUE WorldaccountexpeditionAbility = "attack-abnormal-hit-value"
	WorldaccountexpeditionAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE WorldaccountexpeditionAbility = "defend-abnormal-resistance-value"
)

func (t *WorldaccountexpeditionAbility) UnmarshalText(text []byte) error {
	*t = WorldaccountexpeditionAbility(string(text))
	return nil
}

