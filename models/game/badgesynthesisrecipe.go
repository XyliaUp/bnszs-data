package game

import (
	"bnszs-data/models"
)

// Badgesynthesisrecipe 模型
type Badgesynthesisrecipe struct {
	models.Record
	Alias                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Category                  BadgesynthesisrecipeCategory `bns:"category;key:true;required:true;max:0" json:"category" xml:"category,attr"`
	Score                     int32 `bns:"score;key:true;required:true;min:1;max:300000" json:"score" xml:"score,attr"`
	ResultItem                []string `bns:"result-item;repeat:80;max:0" json:"result-item" xml:"result-item,attr"`
	ResultItemRate            []int16 `bns:"result-item-rate;repeat:80;max:10000;default:0" json:"result-item-rate" xml:"result-item-rate,attr"`
	ResultItemRateSumByGrade  []int32 `bns:"result-item-rate-sum-by-grade;repeat:9;min:-2147483647;default:0" json:"result-item-rate-sum-by-grade" xml:"result-item-rate-sum-by-grade,attr"`
}

// 指定表名
func (Badgesynthesisrecipe) TableName() string {
	return "BadgesynthesisrecipeData.xml"
}

// 指定版本
func (Badgesynthesisrecipe) TableVersion() string {
	return "2.1"
}


// BadgesynthesisrecipeCategory 枚举类型定义
type BadgesynthesisrecipeCategory string

const (
	BadgesynthesisrecipeCategory_NONE BadgesynthesisrecipeCategory = "none"
	BadgesynthesisrecipeCategory_ALL BadgesynthesisrecipeCategory = "all"
	BadgesynthesisrecipeCategory_WEAPON BadgesynthesisrecipeCategory = "weapon"
	BadgesynthesisrecipeCategory_SWORD BadgesynthesisrecipeCategory = "sword"
	BadgesynthesisrecipeCategory_BLADE_MASTER_SWORD BadgesynthesisrecipeCategory = "blade-master-sword"
	BadgesynthesisrecipeCategory_LYN_SWORD BadgesynthesisrecipeCategory = "lyn-sword"
	BadgesynthesisrecipeCategory_GAUNTLET BadgesynthesisrecipeCategory = "gauntlet"
	BadgesynthesisrecipeCategory_STAFF BadgesynthesisrecipeCategory = "staff"
	BadgesynthesisrecipeCategory_AURA_BANGLE BadgesynthesisrecipeCategory = "aura-bangle"
	BadgesynthesisrecipeCategory_DAGGER BadgesynthesisrecipeCategory = "dagger"
	BadgesynthesisrecipeCategory_AXE BadgesynthesisrecipeCategory = "axe"
	BadgesynthesisrecipeCategory_ACCESSORY BadgesynthesisrecipeCategory = "accessory"
	BadgesynthesisrecipeCategory_RING BadgesynthesisrecipeCategory = "ring"
	BadgesynthesisrecipeCategory_EARRING BadgesynthesisrecipeCategory = "earring"
	BadgesynthesisrecipeCategory_NECKLACE BadgesynthesisrecipeCategory = "necklace"
	BadgesynthesisrecipeCategory_BELT BadgesynthesisrecipeCategory = "belt"
	BadgesynthesisrecipeCategory_BRACELET BadgesynthesisrecipeCategory = "bracelet"
	BadgesynthesisrecipeCategory_SOUL BadgesynthesisrecipeCategory = "soul"
	BadgesynthesisrecipeCategory_ASSASSIN_DAGGER BadgesynthesisrecipeCategory = "assassin-dagger"
	BadgesynthesisrecipeCategory_WARLOCK_DAGGER BadgesynthesisrecipeCategory = "warlock-dagger"
	BadgesynthesisrecipeCategory_GEM_1 BadgesynthesisrecipeCategory = "gem-1"
	BadgesynthesisrecipeCategory_GEM_2 BadgesynthesisrecipeCategory = "gem-2"
	BadgesynthesisrecipeCategory_GEM_3 BadgesynthesisrecipeCategory = "gem-3"
	BadgesynthesisrecipeCategory_GEM_4 BadgesynthesisrecipeCategory = "gem-4"
	BadgesynthesisrecipeCategory_GEM_5 BadgesynthesisrecipeCategory = "gem-5"
	BadgesynthesisrecipeCategory_GEM_6 BadgesynthesisrecipeCategory = "gem-6"
	BadgesynthesisrecipeCategory_GEM_7 BadgesynthesisrecipeCategory = "gem-7"
	BadgesynthesisrecipeCategory_GEM_8 BadgesynthesisrecipeCategory = "gem-8"
	BadgesynthesisrecipeCategory_SOUL_2 BadgesynthesisrecipeCategory = "soul-2"
	BadgesynthesisrecipeCategory_GLOVES BadgesynthesisrecipeCategory = "gloves"
	BadgesynthesisrecipeCategory_PET_1 BadgesynthesisrecipeCategory = "pet-1"
	BadgesynthesisrecipeCategory_PET_2 BadgesynthesisrecipeCategory = "pet-2"
	BadgesynthesisrecipeCategory_KUNG_FU_FIGHTER_GAUNTLET BadgesynthesisrecipeCategory = "kung-fu-fighter-gauntlet"
	BadgesynthesisrecipeCategory_SOUL_FIGHTER_GAUNTLET BadgesynthesisrecipeCategory = "soul-fighter-gauntlet"
	BadgesynthesisrecipeCategory_SHOOTER_GUN BadgesynthesisrecipeCategory = "shooter-gun"
	BadgesynthesisrecipeCategory_RUNE_1 BadgesynthesisrecipeCategory = "rune-1"
	BadgesynthesisrecipeCategory_RUNE_2 BadgesynthesisrecipeCategory = "rune-2"
	BadgesynthesisrecipeCategory_WEAPON_ENCHANT_GEM BadgesynthesisrecipeCategory = "weapon-enchant-gem"
	BadgesynthesisrecipeCategory_WEAPON_ENCHANT_GEM_1 BadgesynthesisrecipeCategory = "weapon-enchant-gem-1"
	BadgesynthesisrecipeCategory_WEAPON_ENCHANT_GEM_2 BadgesynthesisrecipeCategory = "weapon-enchant-gem-2"
	BadgesynthesisrecipeCategory_GREAT_SWORD BadgesynthesisrecipeCategory = "great-sword"
	BadgesynthesisrecipeCategory_LONG_BOW BadgesynthesisrecipeCategory = "long-bow"
	BadgesynthesisrecipeCategory_SPEAR BadgesynthesisrecipeCategory = "spear"
	BadgesynthesisrecipeCategory_ORB BadgesynthesisrecipeCategory = "orb"
	BadgesynthesisrecipeCategory_DUAL_BLADE BadgesynthesisrecipeCategory = "dual-blade"
	BadgesynthesisrecipeCategory_NOVA BadgesynthesisrecipeCategory = "nova"
	BadgesynthesisrecipeCategory_BADGE_1 BadgesynthesisrecipeCategory = "badge-1"
	BadgesynthesisrecipeCategory_BADGE_2 BadgesynthesisrecipeCategory = "badge-2"
	BadgesynthesisrecipeCategory_BADGE_3 BadgesynthesisrecipeCategory = "badge-3"
	BadgesynthesisrecipeCategory_BADGE_APPEARANCE BadgesynthesisrecipeCategory = "badge-appearance"
	BadgesynthesisrecipeCategory_ACCESSORY_ENCHANT_GEM BadgesynthesisrecipeCategory = "accessory-enchant-gem"
	BadgesynthesisrecipeCategory_RING_ENCHANT_GEM_1 BadgesynthesisrecipeCategory = "ring-enchant-gem-1"
	BadgesynthesisrecipeCategory_RING_ENCHANT_GEM_2 BadgesynthesisrecipeCategory = "ring-enchant-gem-2"
	BadgesynthesisrecipeCategory_RING_ENCHANT_GEM_3 BadgesynthesisrecipeCategory = "ring-enchant-gem-3"
	BadgesynthesisrecipeCategory_EARRING_ENCHANT_GEM_1 BadgesynthesisrecipeCategory = "earring-enchant-gem-1"
	BadgesynthesisrecipeCategory_EARRING_ENCHANT_GEM_2 BadgesynthesisrecipeCategory = "earring-enchant-gem-2"
	BadgesynthesisrecipeCategory_EARRING_ENCHANT_GEM_3 BadgesynthesisrecipeCategory = "earring-enchant-gem-3"
	BadgesynthesisrecipeCategory_NECKLACE_ENCHANT_GEM_1 BadgesynthesisrecipeCategory = "necklace-enchant-gem-1"
	BadgesynthesisrecipeCategory_NECKLACE_ENCHANT_GEM_2 BadgesynthesisrecipeCategory = "necklace-enchant-gem-2"
	BadgesynthesisrecipeCategory_NECKLACE_ENCHANT_GEM_3 BadgesynthesisrecipeCategory = "necklace-enchant-gem-3"
	BadgesynthesisrecipeCategory_BELT_ENCHANT_GEM_1 BadgesynthesisrecipeCategory = "belt-enchant-gem-1"
	BadgesynthesisrecipeCategory_BELT_ENCHANT_GEM_2 BadgesynthesisrecipeCategory = "belt-enchant-gem-2"
	BadgesynthesisrecipeCategory_BELT_ENCHANT_GEM_3 BadgesynthesisrecipeCategory = "belt-enchant-gem-3"
	BadgesynthesisrecipeCategory_BRACELET_ENCHANT_GEM_1 BadgesynthesisrecipeCategory = "bracelet-enchant-gem-1"
	BadgesynthesisrecipeCategory_BRACELET_ENCHANT_GEM_2 BadgesynthesisrecipeCategory = "bracelet-enchant-gem-2"
	BadgesynthesisrecipeCategory_BRACELET_ENCHANT_GEM_3 BadgesynthesisrecipeCategory = "bracelet-enchant-gem-3"
	BadgesynthesisrecipeCategory_GLOVES_ENCHANT_GEM_1 BadgesynthesisrecipeCategory = "gloves-enchant-gem-1"
	BadgesynthesisrecipeCategory_GLOVES_ENCHANT_GEM_2 BadgesynthesisrecipeCategory = "gloves-enchant-gem-2"
	BadgesynthesisrecipeCategory_GLOVES_ENCHANT_GEM_3 BadgesynthesisrecipeCategory = "gloves-enchant-gem-3"
	BadgesynthesisrecipeCategory_INSTRUMENT BadgesynthesisrecipeCategory = "instrument"
	BadgesynthesisrecipeCategory_ARMLET_1 BadgesynthesisrecipeCategory = "armlet-1"
	BadgesynthesisrecipeCategory_ARMLET_2 BadgesynthesisrecipeCategory = "armlet-2"
)

func (t *BadgesynthesisrecipeCategory) UnmarshalText(text []byte) error {
	*t = BadgesynthesisrecipeCategory(string(text))
	return nil
}

