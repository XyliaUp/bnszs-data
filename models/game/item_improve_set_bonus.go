package game

import (
	"bnszs-data/models"
)

// ItemImproveSetBonus 模型
type ItemImproveSetBonus struct {
	models.Record
	Id                                  int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                                string `bns:"name;max:0" json:"name" xml:"name,attr"`
	TargetItem                          []string `bns:"target-item;repeat:20;max:0" json:"target-item" xml:"target-item,attr"`
	TargetItemConditionType             ItemImproveSetBonusTargetItemConditionType `bns:"target-item-condition-type;repeat:20;max:0;default:all" json:"target-item-condition-type" xml:"target-item-condition-type,attr"`
	TargetEquipPos                      ItemImproveSetBonusTargetEquipPos `bns:"target-equip-pos;repeat:20;max:0;default:none" json:"target-equip-pos" xml:"target-equip-pos,attr"`
	TargetEquipPosIcon                  []models.Icon `bns:"target-equip-pos-icon;repeat:20;max:32767;default:none" json:"target-equip-pos-icon" xml:"target-equip-pos-icon,attr"`
	MinItemGrade                        int8 `bns:"min-item-grade;max:9;default:0" json:"min-item-grade" xml:"min-item-grade,attr"`
	TotalImproveLevel                   []int16 `bns:"total-improve-level;repeat:30;min:-32768;max:32767;default:0" json:"total-improve-level" xml:"total-improve-level,attr"`
	TotalImproveLevelEffect             []string `bns:"total-improve-level-effect;repeat:30;max:0" json:"total-improve-level-effect" xml:"total-improve-level-effect,attr"`
	TotalImproveLevelEffectDescription  []string `bns:"total-improve-level-effect-description;repeat:30;max:0" json:"total-improve-level-effect-description" xml:"total-improve-level-effect-description,attr"`
	TotalImproveLevelAbility            ItemImproveSetBonusTotalImproveLevelAbility `bns:"total-improve-level-ability;repeat:30;max:0;default:none" json:"total-improve-level-ability" xml:"total-improve-level-ability,attr"`
	TotalImproveLevelAbilityValue       []int32 `bns:"total-improve-level-ability-value;repeat:30;max:1000000;default:0" json:"total-improve-level-ability-value" xml:"total-improve-level-ability-value,attr"`
	TotalImproveLevelAbilityBaseValue   []int32 `bns:"total-improve-level-ability-base-value;repeat:30;max:1000000;default:0" json:"total-improve-level-ability-base-value" xml:"total-improve-level-ability-base-value,attr"`
	TotalImproveLevelConditionEvent     []string `bns:"total-improve-level-condition-event;repeat:30;max:0" json:"total-improve-level-condition-event" xml:"total-improve-level-condition-event,attr"`
	MinImproveLevel                     []int16 `bns:"min-improve-level;repeat:30;min:-32768;max:32767;default:0" json:"min-improve-level" xml:"min-improve-level,attr"`
	MinImproveLevelEffect               []string `bns:"min-improve-level-effect;repeat:30;max:0" json:"min-improve-level-effect" xml:"min-improve-level-effect,attr"`
	MinImproveLevelEffectDescription    []string `bns:"min-improve-level-effect-description;repeat:30;max:0" json:"min-improve-level-effect-description" xml:"min-improve-level-effect-description,attr"`
	MinImproveLevelAbility              ItemImproveSetBonusMinImproveLevelAbility `bns:"min-improve-level-ability;repeat:30;max:0;default:none" json:"min-improve-level-ability" xml:"min-improve-level-ability,attr"`
	MinImproveLevelAbilityValue         []int32 `bns:"min-improve-level-ability-value;repeat:30;max:1000000;default:0" json:"min-improve-level-ability-value" xml:"min-improve-level-ability-value,attr"`
	MinImproveLevelAbilityBaseValue     []int32 `bns:"min-improve-level-ability-base-value;repeat:30;max:1000000;default:0" json:"min-improve-level-ability-base-value" xml:"min-improve-level-ability-base-value,attr"`
	MinImproveLevelConditionEvent       []string `bns:"min-improve-level-condition-event;repeat:30;max:0" json:"min-improve-level-condition-event" xml:"min-improve-level-condition-event,attr"`
}

// 指定表名
func (ItemImproveSetBonus) TableName() string {
	return "ItemImproveSetBonusData.xml"
}

// 指定版本
func (ItemImproveSetBonus) TableVersion() string {
	return "6.0"
}


// ItemImproveSetBonusTargetItemConditionType 枚举类型定义
type ItemImproveSetBonusTargetItemConditionType string

const (
	ItemImproveSetBonusTargetItemConditionType_NONE ItemImproveSetBonusTargetItemConditionType = "none"
	ItemImproveSetBonusTargetItemConditionType_ALL ItemImproveSetBonusTargetItemConditionType = "all"
	ItemImproveSetBonusTargetItemConditionType_WEAPON ItemImproveSetBonusTargetItemConditionType = "weapon"
	ItemImproveSetBonusTargetItemConditionType_SWORD ItemImproveSetBonusTargetItemConditionType = "sword"
	ItemImproveSetBonusTargetItemConditionType_BLADE_MASTER_SWORD ItemImproveSetBonusTargetItemConditionType = "blade-master-sword"
	ItemImproveSetBonusTargetItemConditionType_LYN_SWORD ItemImproveSetBonusTargetItemConditionType = "lyn-sword"
	ItemImproveSetBonusTargetItemConditionType_GAUNTLET ItemImproveSetBonusTargetItemConditionType = "gauntlet"
	ItemImproveSetBonusTargetItemConditionType_STAFF ItemImproveSetBonusTargetItemConditionType = "staff"
	ItemImproveSetBonusTargetItemConditionType_AURA_BANGLE ItemImproveSetBonusTargetItemConditionType = "aura-bangle"
	ItemImproveSetBonusTargetItemConditionType_DAGGER ItemImproveSetBonusTargetItemConditionType = "dagger"
	ItemImproveSetBonusTargetItemConditionType_AXE ItemImproveSetBonusTargetItemConditionType = "axe"
	ItemImproveSetBonusTargetItemConditionType_ACCESSORY ItemImproveSetBonusTargetItemConditionType = "accessory"
	ItemImproveSetBonusTargetItemConditionType_RING ItemImproveSetBonusTargetItemConditionType = "ring"
	ItemImproveSetBonusTargetItemConditionType_EARRING ItemImproveSetBonusTargetItemConditionType = "earring"
	ItemImproveSetBonusTargetItemConditionType_NECKLACE ItemImproveSetBonusTargetItemConditionType = "necklace"
	ItemImproveSetBonusTargetItemConditionType_BELT ItemImproveSetBonusTargetItemConditionType = "belt"
	ItemImproveSetBonusTargetItemConditionType_BRACELET ItemImproveSetBonusTargetItemConditionType = "bracelet"
	ItemImproveSetBonusTargetItemConditionType_SOUL ItemImproveSetBonusTargetItemConditionType = "soul"
	ItemImproveSetBonusTargetItemConditionType_ASSASSIN_DAGGER ItemImproveSetBonusTargetItemConditionType = "assassin-dagger"
	ItemImproveSetBonusTargetItemConditionType_WARLOCK_DAGGER ItemImproveSetBonusTargetItemConditionType = "warlock-dagger"
	ItemImproveSetBonusTargetItemConditionType_GEM_1 ItemImproveSetBonusTargetItemConditionType = "gem-1"
	ItemImproveSetBonusTargetItemConditionType_GEM_2 ItemImproveSetBonusTargetItemConditionType = "gem-2"
	ItemImproveSetBonusTargetItemConditionType_GEM_3 ItemImproveSetBonusTargetItemConditionType = "gem-3"
	ItemImproveSetBonusTargetItemConditionType_GEM_4 ItemImproveSetBonusTargetItemConditionType = "gem-4"
	ItemImproveSetBonusTargetItemConditionType_GEM_5 ItemImproveSetBonusTargetItemConditionType = "gem-5"
	ItemImproveSetBonusTargetItemConditionType_GEM_6 ItemImproveSetBonusTargetItemConditionType = "gem-6"
	ItemImproveSetBonusTargetItemConditionType_GEM_7 ItemImproveSetBonusTargetItemConditionType = "gem-7"
	ItemImproveSetBonusTargetItemConditionType_GEM_8 ItemImproveSetBonusTargetItemConditionType = "gem-8"
	ItemImproveSetBonusTargetItemConditionType_SOUL_2 ItemImproveSetBonusTargetItemConditionType = "soul-2"
	ItemImproveSetBonusTargetItemConditionType_GLOVES ItemImproveSetBonusTargetItemConditionType = "gloves"
	ItemImproveSetBonusTargetItemConditionType_PET_1 ItemImproveSetBonusTargetItemConditionType = "pet-1"
	ItemImproveSetBonusTargetItemConditionType_PET_2 ItemImproveSetBonusTargetItemConditionType = "pet-2"
	ItemImproveSetBonusTargetItemConditionType_KUNG_FU_FIGHTER_GAUNTLET ItemImproveSetBonusTargetItemConditionType = "kung-fu-fighter-gauntlet"
	ItemImproveSetBonusTargetItemConditionType_SOUL_FIGHTER_GAUNTLET ItemImproveSetBonusTargetItemConditionType = "soul-fighter-gauntlet"
	ItemImproveSetBonusTargetItemConditionType_SHOOTER_GUN ItemImproveSetBonusTargetItemConditionType = "shooter-gun"
	ItemImproveSetBonusTargetItemConditionType_RUNE_1 ItemImproveSetBonusTargetItemConditionType = "rune-1"
	ItemImproveSetBonusTargetItemConditionType_RUNE_2 ItemImproveSetBonusTargetItemConditionType = "rune-2"
	ItemImproveSetBonusTargetItemConditionType_WEAPON_ENCHANT_GEM ItemImproveSetBonusTargetItemConditionType = "weapon-enchant-gem"
	ItemImproveSetBonusTargetItemConditionType_WEAPON_ENCHANT_GEM_1 ItemImproveSetBonusTargetItemConditionType = "weapon-enchant-gem-1"
	ItemImproveSetBonusTargetItemConditionType_WEAPON_ENCHANT_GEM_2 ItemImproveSetBonusTargetItemConditionType = "weapon-enchant-gem-2"
	ItemImproveSetBonusTargetItemConditionType_GREAT_SWORD ItemImproveSetBonusTargetItemConditionType = "great-sword"
	ItemImproveSetBonusTargetItemConditionType_LONG_BOW ItemImproveSetBonusTargetItemConditionType = "long-bow"
	ItemImproveSetBonusTargetItemConditionType_SPEAR ItemImproveSetBonusTargetItemConditionType = "spear"
	ItemImproveSetBonusTargetItemConditionType_ORB ItemImproveSetBonusTargetItemConditionType = "orb"
	ItemImproveSetBonusTargetItemConditionType_DUAL_BLADE ItemImproveSetBonusTargetItemConditionType = "dual-blade"
	ItemImproveSetBonusTargetItemConditionType_NOVA ItemImproveSetBonusTargetItemConditionType = "nova"
	ItemImproveSetBonusTargetItemConditionType_BADGE_1 ItemImproveSetBonusTargetItemConditionType = "badge-1"
	ItemImproveSetBonusTargetItemConditionType_BADGE_2 ItemImproveSetBonusTargetItemConditionType = "badge-2"
	ItemImproveSetBonusTargetItemConditionType_BADGE_3 ItemImproveSetBonusTargetItemConditionType = "badge-3"
	ItemImproveSetBonusTargetItemConditionType_BADGE_APPEARANCE ItemImproveSetBonusTargetItemConditionType = "badge-appearance"
	ItemImproveSetBonusTargetItemConditionType_ACCESSORY_ENCHANT_GEM ItemImproveSetBonusTargetItemConditionType = "accessory-enchant-gem"
	ItemImproveSetBonusTargetItemConditionType_RING_ENCHANT_GEM_1 ItemImproveSetBonusTargetItemConditionType = "ring-enchant-gem-1"
	ItemImproveSetBonusTargetItemConditionType_RING_ENCHANT_GEM_2 ItemImproveSetBonusTargetItemConditionType = "ring-enchant-gem-2"
	ItemImproveSetBonusTargetItemConditionType_RING_ENCHANT_GEM_3 ItemImproveSetBonusTargetItemConditionType = "ring-enchant-gem-3"
	ItemImproveSetBonusTargetItemConditionType_EARRING_ENCHANT_GEM_1 ItemImproveSetBonusTargetItemConditionType = "earring-enchant-gem-1"
	ItemImproveSetBonusTargetItemConditionType_EARRING_ENCHANT_GEM_2 ItemImproveSetBonusTargetItemConditionType = "earring-enchant-gem-2"
	ItemImproveSetBonusTargetItemConditionType_EARRING_ENCHANT_GEM_3 ItemImproveSetBonusTargetItemConditionType = "earring-enchant-gem-3"
	ItemImproveSetBonusTargetItemConditionType_NECKLACE_ENCHANT_GEM_1 ItemImproveSetBonusTargetItemConditionType = "necklace-enchant-gem-1"
	ItemImproveSetBonusTargetItemConditionType_NECKLACE_ENCHANT_GEM_2 ItemImproveSetBonusTargetItemConditionType = "necklace-enchant-gem-2"
	ItemImproveSetBonusTargetItemConditionType_NECKLACE_ENCHANT_GEM_3 ItemImproveSetBonusTargetItemConditionType = "necklace-enchant-gem-3"
	ItemImproveSetBonusTargetItemConditionType_BELT_ENCHANT_GEM_1 ItemImproveSetBonusTargetItemConditionType = "belt-enchant-gem-1"
	ItemImproveSetBonusTargetItemConditionType_BELT_ENCHANT_GEM_2 ItemImproveSetBonusTargetItemConditionType = "belt-enchant-gem-2"
	ItemImproveSetBonusTargetItemConditionType_BELT_ENCHANT_GEM_3 ItemImproveSetBonusTargetItemConditionType = "belt-enchant-gem-3"
	ItemImproveSetBonusTargetItemConditionType_BRACELET_ENCHANT_GEM_1 ItemImproveSetBonusTargetItemConditionType = "bracelet-enchant-gem-1"
	ItemImproveSetBonusTargetItemConditionType_BRACELET_ENCHANT_GEM_2 ItemImproveSetBonusTargetItemConditionType = "bracelet-enchant-gem-2"
	ItemImproveSetBonusTargetItemConditionType_BRACELET_ENCHANT_GEM_3 ItemImproveSetBonusTargetItemConditionType = "bracelet-enchant-gem-3"
	ItemImproveSetBonusTargetItemConditionType_GLOVES_ENCHANT_GEM_1 ItemImproveSetBonusTargetItemConditionType = "gloves-enchant-gem-1"
	ItemImproveSetBonusTargetItemConditionType_GLOVES_ENCHANT_GEM_2 ItemImproveSetBonusTargetItemConditionType = "gloves-enchant-gem-2"
	ItemImproveSetBonusTargetItemConditionType_GLOVES_ENCHANT_GEM_3 ItemImproveSetBonusTargetItemConditionType = "gloves-enchant-gem-3"
	ItemImproveSetBonusTargetItemConditionType_INSTRUMENT ItemImproveSetBonusTargetItemConditionType = "instrument"
	ItemImproveSetBonusTargetItemConditionType_ARMLET_1 ItemImproveSetBonusTargetItemConditionType = "armlet-1"
	ItemImproveSetBonusTargetItemConditionType_ARMLET_2 ItemImproveSetBonusTargetItemConditionType = "armlet-2"
)

func (t *ItemImproveSetBonusTargetItemConditionType) UnmarshalText(text []byte) error {
	*t = ItemImproveSetBonusTargetItemConditionType(string(text))
	return nil
}


// ItemImproveSetBonusTargetEquipPos 枚举类型定义
type ItemImproveSetBonusTargetEquipPos string

const (
	ItemImproveSetBonusTargetEquipPos_NONE ItemImproveSetBonusTargetEquipPos = "none"
	ItemImproveSetBonusTargetEquipPos_HAND ItemImproveSetBonusTargetEquipPos = "hand"
	ItemImproveSetBonusTargetEquipPos_BODY ItemImproveSetBonusTargetEquipPos = "body"
	ItemImproveSetBonusTargetEquipPos_EAR ItemImproveSetBonusTargetEquipPos = "ear"
	ItemImproveSetBonusTargetEquipPos_EYE ItemImproveSetBonusTargetEquipPos = "eye"
	ItemImproveSetBonusTargetEquipPos_HEAD ItemImproveSetBonusTargetEquipPos = "head"
	ItemImproveSetBonusTargetEquipPos_FINGER ItemImproveSetBonusTargetEquipPos = "finger"
	ItemImproveSetBonusTargetEquipPos_NECK ItemImproveSetBonusTargetEquipPos = "neck"
	ItemImproveSetBonusTargetEquipPos_GEM_1 ItemImproveSetBonusTargetEquipPos = "gem-1"
	ItemImproveSetBonusTargetEquipPos_GEM_2 ItemImproveSetBonusTargetEquipPos = "gem-2"
	ItemImproveSetBonusTargetEquipPos_GEM_3 ItemImproveSetBonusTargetEquipPos = "gem-3"
	ItemImproveSetBonusTargetEquipPos_GEM_4 ItemImproveSetBonusTargetEquipPos = "gem-4"
	ItemImproveSetBonusTargetEquipPos_GEM_5 ItemImproveSetBonusTargetEquipPos = "gem-5"
	ItemImproveSetBonusTargetEquipPos_GEM_6 ItemImproveSetBonusTargetEquipPos = "gem-6"
	ItemImproveSetBonusTargetEquipPos_GEM_7 ItemImproveSetBonusTargetEquipPos = "gem-7"
	ItemImproveSetBonusTargetEquipPos_GEM_8 ItemImproveSetBonusTargetEquipPos = "gem-8"
	ItemImproveSetBonusTargetEquipPos_WRIST ItemImproveSetBonusTargetEquipPos = "wrist"
	ItemImproveSetBonusTargetEquipPos_WAIST ItemImproveSetBonusTargetEquipPos = "waist"
	ItemImproveSetBonusTargetEquipPos_BODY_ATTACH ItemImproveSetBonusTargetEquipPos = "body-attach"
	ItemImproveSetBonusTargetEquipPos_SUMMONED_BODY ItemImproveSetBonusTargetEquipPos = "summoned-body"
	ItemImproveSetBonusTargetEquipPos_SUMMONED_HEAD ItemImproveSetBonusTargetEquipPos = "summoned-head"
	ItemImproveSetBonusTargetEquipPos_SUMMONED_ATTACH ItemImproveSetBonusTargetEquipPos = "summoned-attach"
	ItemImproveSetBonusTargetEquipPos_SOUL ItemImproveSetBonusTargetEquipPos = "soul"
	ItemImproveSetBonusTargetEquipPos_PRESET_GEM_1 ItemImproveSetBonusTargetEquipPos = "preset-gem-1"
	ItemImproveSetBonusTargetEquipPos_PRESET_GEM_2 ItemImproveSetBonusTargetEquipPos = "preset-gem-2"
	ItemImproveSetBonusTargetEquipPos_PRESET_GEM_3 ItemImproveSetBonusTargetEquipPos = "preset-gem-3"
	ItemImproveSetBonusTargetEquipPos_PRESET_GEM_4 ItemImproveSetBonusTargetEquipPos = "preset-gem-4"
	ItemImproveSetBonusTargetEquipPos_PRESET_GEM_5 ItemImproveSetBonusTargetEquipPos = "preset-gem-5"
	ItemImproveSetBonusTargetEquipPos_PRESET_GEM_6 ItemImproveSetBonusTargetEquipPos = "preset-gem-6"
	ItemImproveSetBonusTargetEquipPos_PRESET_GEM_7 ItemImproveSetBonusTargetEquipPos = "preset-gem-7"
	ItemImproveSetBonusTargetEquipPos_PRESET_GEM_8 ItemImproveSetBonusTargetEquipPos = "preset-gem-8"
	ItemImproveSetBonusTargetEquipPos_SOUL_2 ItemImproveSetBonusTargetEquipPos = "soul-2"
	ItemImproveSetBonusTargetEquipPos_GLOVES ItemImproveSetBonusTargetEquipPos = "gloves"
	ItemImproveSetBonusTargetEquipPos_PET_1 ItemImproveSetBonusTargetEquipPos = "pet-1"
	ItemImproveSetBonusTargetEquipPos_PET_2 ItemImproveSetBonusTargetEquipPos = "pet-2"
	ItemImproveSetBonusTargetEquipPos_RUNE_1 ItemImproveSetBonusTargetEquipPos = "rune-1"
	ItemImproveSetBonusTargetEquipPos_RUNE_2 ItemImproveSetBonusTargetEquipPos = "rune-2"
	ItemImproveSetBonusTargetEquipPos_NOVA ItemImproveSetBonusTargetEquipPos = "nova"
	ItemImproveSetBonusTargetEquipPos_VEHICLE ItemImproveSetBonusTargetEquipPos = "vehicle"
	ItemImproveSetBonusTargetEquipPos_PRESET_HAND ItemImproveSetBonusTargetEquipPos = "preset-hand"
	ItemImproveSetBonusTargetEquipPos_PRESET_EAR ItemImproveSetBonusTargetEquipPos = "preset-ear"
	ItemImproveSetBonusTargetEquipPos_PRESET_FINGER ItemImproveSetBonusTargetEquipPos = "preset-finger"
	ItemImproveSetBonusTargetEquipPos_PRESET_NECK ItemImproveSetBonusTargetEquipPos = "preset-neck"
	ItemImproveSetBonusTargetEquipPos_PRESET_WRIST ItemImproveSetBonusTargetEquipPos = "preset-wrist"
	ItemImproveSetBonusTargetEquipPos_PRESET_WAIST ItemImproveSetBonusTargetEquipPos = "preset-waist"
	ItemImproveSetBonusTargetEquipPos_PRESET_SOUL ItemImproveSetBonusTargetEquipPos = "preset-soul"
	ItemImproveSetBonusTargetEquipPos_PRESET_SOUL_2 ItemImproveSetBonusTargetEquipPos = "preset-soul-2"
	ItemImproveSetBonusTargetEquipPos_PRESET_GLOVES ItemImproveSetBonusTargetEquipPos = "preset-gloves"
	ItemImproveSetBonusTargetEquipPos_PRESET_PET_1 ItemImproveSetBonusTargetEquipPos = "preset-pet-1"
	ItemImproveSetBonusTargetEquipPos_PRESET_PET_2 ItemImproveSetBonusTargetEquipPos = "preset-pet-2"
	ItemImproveSetBonusTargetEquipPos_PRESET_RUNE_1 ItemImproveSetBonusTargetEquipPos = "preset-rune-1"
	ItemImproveSetBonusTargetEquipPos_PRESET_RUNE_2 ItemImproveSetBonusTargetEquipPos = "preset-rune-2"
	ItemImproveSetBonusTargetEquipPos_PRESET_NOVA ItemImproveSetBonusTargetEquipPos = "preset-nova"
	ItemImproveSetBonusTargetEquipPos_PRESET_VEHICLE ItemImproveSetBonusTargetEquipPos = "preset-vehicle"
	ItemImproveSetBonusTargetEquipPos_NORMAL_STATE_APPEARANCE ItemImproveSetBonusTargetEquipPos = "normal-state-appearance"
	ItemImproveSetBonusTargetEquipPos_IDLE_STATE_APPEARANCE ItemImproveSetBonusTargetEquipPos = "idle-state-appearance"
	ItemImproveSetBonusTargetEquipPos_CHATTING_SYMBOL ItemImproveSetBonusTargetEquipPos = "chatting-symbol"
	ItemImproveSetBonusTargetEquipPos_PORTRAIT_APPEARANCE ItemImproveSetBonusTargetEquipPos = "portrait-appearance"
	ItemImproveSetBonusTargetEquipPos_HYPERMOVE_APPEARANCE ItemImproveSetBonusTargetEquipPos = "hypermove-appearance"
	ItemImproveSetBonusTargetEquipPos_HAND_APPEARANCE ItemImproveSetBonusTargetEquipPos = "hand-appearance"
	ItemImproveSetBonusTargetEquipPos_PET_1_APPEARANCE ItemImproveSetBonusTargetEquipPos = "pet-1-appearance"
	ItemImproveSetBonusTargetEquipPos_NAME_PLATE_APPEARANCE ItemImproveSetBonusTargetEquipPos = "name-plate-appearance"
	ItemImproveSetBonusTargetEquipPos_SPEECH_BUBBLE_APPEARANCE ItemImproveSetBonusTargetEquipPos = "speech-bubble-appearance"
	ItemImproveSetBonusTargetEquipPos_TALK_SOCIAL ItemImproveSetBonusTargetEquipPos = "talk-social"
	ItemImproveSetBonusTargetEquipPos_ARMLET_1 ItemImproveSetBonusTargetEquipPos = "armlet-1"
	ItemImproveSetBonusTargetEquipPos_ARMLET_2 ItemImproveSetBonusTargetEquipPos = "armlet-2"
	ItemImproveSetBonusTargetEquipPos_PRESET_ARMLET_1 ItemImproveSetBonusTargetEquipPos = "preset-armlet-1"
	ItemImproveSetBonusTargetEquipPos_PRESET_ARMLET_2 ItemImproveSetBonusTargetEquipPos = "preset-armlet-2"
)

func (t *ItemImproveSetBonusTargetEquipPos) UnmarshalText(text []byte) error {
	*t = ItemImproveSetBonusTargetEquipPos(string(text))
	return nil
}


// ItemImproveSetBonusTotalImproveLevelAbility 枚举类型定义
type ItemImproveSetBonusTotalImproveLevelAbility string

const (
	ItemImproveSetBonusTotalImproveLevelAbility_NONE ItemImproveSetBonusTotalImproveLevelAbility = "none"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_POWER_CREATURE_MIN_MAX ItemImproveSetBonusTotalImproveLevelAbility = "attack-power-creature-min-max"
	ItemImproveSetBonusTotalImproveLevelAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX ItemImproveSetBonusTotalImproveLevelAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	ItemImproveSetBonusTotalImproveLevelAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX ItemImproveSetBonusTotalImproveLevelAbility = "pvp-attack-power-creature-min-max"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_HIT_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "attack-hit-value"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_CRITICAL_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "attack-critical-value"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_CRITICAL_DAMAGE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "attack-critical-damage-value"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_ATTRIBUTE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "attack-attribute-value"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_PIERCE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "attack-pierce-value"
	ItemImproveSetBonusTotalImproveLevelAbility_ABNORMAL_ATTACK_POWER_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "abnormal-attack-power-value"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-1-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-2-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-3-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-4-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-5-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-6-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-7-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-1-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-2-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-3-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-4-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-5-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-6-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-7-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-8-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-9-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-10-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-11-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-12-attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_MAX_HP ItemImproveSetBonusTotalImproveLevelAbility = "max-hp"
	ItemImproveSetBonusTotalImproveLevelAbility_DEFEND_POWER_CREATURE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "defend-power-creature-value"
	ItemImproveSetBonusTotalImproveLevelAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "pve-boss-level-npc-defend-power-creature-value"
	ItemImproveSetBonusTotalImproveLevelAbility_PVP_DEFEND_POWER_CREATURE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "pvp-defend-power-creature-value"
	ItemImproveSetBonusTotalImproveLevelAbility_DEFEND_DODGE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "defend-dodge-value"
	ItemImproveSetBonusTotalImproveLevelAbility_DEFEND_PARRY_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "defend-parry-value"
	ItemImproveSetBonusTotalImproveLevelAbility_DEFEND_CRITICAL_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "defend-critical-value"
	ItemImproveSetBonusTotalImproveLevelAbility_HP_REGEN ItemImproveSetBonusTotalImproveLevelAbility = "hp-regen"
	ItemImproveSetBonusTotalImproveLevelAbility_HEAL_POWER_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "heal-power-value"
	ItemImproveSetBonusTotalImproveLevelAbility_ABNORMAL_DEFEND_POWER_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "abnormal-defend-power-value"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-1-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-2-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-3-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-4-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-5-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-6-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "race-type-7-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-1-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-2-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-3-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-4-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-5-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-6-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-7-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-8-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-9-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-10-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-11-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attribute-type-12-defend-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_R_ATTACK_STIFF_DURATION_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-attack-stiff-duration-value"
	ItemImproveSetBonusTotalImproveLevelAbility_R_DEFEND_STIFF_DURATION_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-defend-stiff-duration-value"
	ItemImproveSetBonusTotalImproveLevelAbility_R_ATTACK_CONCENTRATE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-attack-concentrate-value"
	ItemImproveSetBonusTotalImproveLevelAbility_R_AOE_DEFEND_POWER_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-aoe-defend-power-value"
	ItemImproveSetBonusTotalImproveLevelAbility_R_DEFEND_STRENGTH_CREATURE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-defend-strength-creature-value"
	ItemImproveSetBonusTotalImproveLevelAbility_R_ATTACK_PRECISE_CREATURE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-attack-precise-creature-value"
	ItemImproveSetBonusTotalImproveLevelAbility_R_ATTACK_AOE_PIERCE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-attack-aoe-pierce-value"
	ItemImproveSetBonusTotalImproveLevelAbility_R_ATTACK_ABNORMAL_HIT_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-attack-abnormal-hit-value"
	ItemImproveSetBonusTotalImproveLevelAbility_R_DEFEND_ABNORMAL_DODGE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-defend-abnormal-dodge-value"
	ItemImproveSetBonusTotalImproveLevelAbility_R_SUPPORT_POWER_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "r-support-power-value"
	ItemImproveSetBonusTotalImproveLevelAbility_DEFEND_CRITICAL_DAMAGE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "defend-critical-damage-value"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_ATTRIBUTE_BASE_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attack-attribute-base-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_CRITICAL_DAMAGE_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attack-critical-damage-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attack-damage-modify-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_CRITICAL_BASE_PERCENT ItemImproveSetBonusTotalImproveLevelAbility = "attack-critical-base-percent"
	ItemImproveSetBonusTotalImproveLevelAbility_ATTACK_ABNORMAL_HIT_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "attack-abnormal-hit-value"
	ItemImproveSetBonusTotalImproveLevelAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE ItemImproveSetBonusTotalImproveLevelAbility = "defend-abnormal-resistance-value"
)

func (t *ItemImproveSetBonusTotalImproveLevelAbility) UnmarshalText(text []byte) error {
	*t = ItemImproveSetBonusTotalImproveLevelAbility(string(text))
	return nil
}


// ItemImproveSetBonusMinImproveLevelAbility 枚举类型定义
type ItemImproveSetBonusMinImproveLevelAbility string

const (
	ItemImproveSetBonusMinImproveLevelAbility_NONE ItemImproveSetBonusMinImproveLevelAbility = "none"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_POWER_CREATURE_MIN_MAX ItemImproveSetBonusMinImproveLevelAbility = "attack-power-creature-min-max"
	ItemImproveSetBonusMinImproveLevelAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX ItemImproveSetBonusMinImproveLevelAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	ItemImproveSetBonusMinImproveLevelAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX ItemImproveSetBonusMinImproveLevelAbility = "pvp-attack-power-creature-min-max"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_HIT_VALUE ItemImproveSetBonusMinImproveLevelAbility = "attack-hit-value"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_CRITICAL_VALUE ItemImproveSetBonusMinImproveLevelAbility = "attack-critical-value"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_CRITICAL_DAMAGE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "attack-critical-damage-value"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_ATTRIBUTE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "attack-attribute-value"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_PIERCE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "attack-pierce-value"
	ItemImproveSetBonusMinImproveLevelAbility_ABNORMAL_ATTACK_POWER_VALUE ItemImproveSetBonusMinImproveLevelAbility = "abnormal-attack-power-value"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-1-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-2-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-3-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-4-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-5-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-6-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-7-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-1-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-2-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-3-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-4-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-5-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-6-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-7-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-8-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-9-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-10-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-11-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-12-attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_MAX_HP ItemImproveSetBonusMinImproveLevelAbility = "max-hp"
	ItemImproveSetBonusMinImproveLevelAbility_DEFEND_POWER_CREATURE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "defend-power-creature-value"
	ItemImproveSetBonusMinImproveLevelAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "pve-boss-level-npc-defend-power-creature-value"
	ItemImproveSetBonusMinImproveLevelAbility_PVP_DEFEND_POWER_CREATURE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "pvp-defend-power-creature-value"
	ItemImproveSetBonusMinImproveLevelAbility_DEFEND_DODGE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "defend-dodge-value"
	ItemImproveSetBonusMinImproveLevelAbility_DEFEND_PARRY_VALUE ItemImproveSetBonusMinImproveLevelAbility = "defend-parry-value"
	ItemImproveSetBonusMinImproveLevelAbility_DEFEND_CRITICAL_VALUE ItemImproveSetBonusMinImproveLevelAbility = "defend-critical-value"
	ItemImproveSetBonusMinImproveLevelAbility_HP_REGEN ItemImproveSetBonusMinImproveLevelAbility = "hp-regen"
	ItemImproveSetBonusMinImproveLevelAbility_HEAL_POWER_VALUE ItemImproveSetBonusMinImproveLevelAbility = "heal-power-value"
	ItemImproveSetBonusMinImproveLevelAbility_ABNORMAL_DEFEND_POWER_VALUE ItemImproveSetBonusMinImproveLevelAbility = "abnormal-defend-power-value"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-1-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-2-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-3-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-4-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-5-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-6-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "race-type-7-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-1-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-2-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-3-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-4-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-5-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-6-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-7-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-8-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-9-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-10-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-11-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attribute-type-12-defend-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_R_ATTACK_STIFF_DURATION_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-attack-stiff-duration-value"
	ItemImproveSetBonusMinImproveLevelAbility_R_DEFEND_STIFF_DURATION_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-defend-stiff-duration-value"
	ItemImproveSetBonusMinImproveLevelAbility_R_ATTACK_CONCENTRATE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-attack-concentrate-value"
	ItemImproveSetBonusMinImproveLevelAbility_R_AOE_DEFEND_POWER_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-aoe-defend-power-value"
	ItemImproveSetBonusMinImproveLevelAbility_R_DEFEND_STRENGTH_CREATURE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-defend-strength-creature-value"
	ItemImproveSetBonusMinImproveLevelAbility_R_ATTACK_PRECISE_CREATURE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-attack-precise-creature-value"
	ItemImproveSetBonusMinImproveLevelAbility_R_ATTACK_AOE_PIERCE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-attack-aoe-pierce-value"
	ItemImproveSetBonusMinImproveLevelAbility_R_ATTACK_ABNORMAL_HIT_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-attack-abnormal-hit-value"
	ItemImproveSetBonusMinImproveLevelAbility_R_DEFEND_ABNORMAL_DODGE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-defend-abnormal-dodge-value"
	ItemImproveSetBonusMinImproveLevelAbility_R_SUPPORT_POWER_VALUE ItemImproveSetBonusMinImproveLevelAbility = "r-support-power-value"
	ItemImproveSetBonusMinImproveLevelAbility_DEFEND_CRITICAL_DAMAGE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "defend-critical-damage-value"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_ATTRIBUTE_BASE_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attack-attribute-base-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_CRITICAL_DAMAGE_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attack-critical-damage-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attack-damage-modify-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_CRITICAL_BASE_PERCENT ItemImproveSetBonusMinImproveLevelAbility = "attack-critical-base-percent"
	ItemImproveSetBonusMinImproveLevelAbility_ATTACK_ABNORMAL_HIT_VALUE ItemImproveSetBonusMinImproveLevelAbility = "attack-abnormal-hit-value"
	ItemImproveSetBonusMinImproveLevelAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE ItemImproveSetBonusMinImproveLevelAbility = "defend-abnormal-resistance-value"
)

func (t *ItemImproveSetBonusMinImproveLevelAbility) UnmarshalText(text []byte) error {
	*t = ItemImproveSetBonusMinImproveLevelAbility(string(text))
	return nil
}

