package game

import (
	"bnszs-data/models"
)

// Attractionrewardsummary 模型
type Attractionrewardsummary struct {
	models.Record
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                           AttractionrewardsummaryPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	RewardItemCommon                    []string `bns:"reward-item-common;repeat:24;max:0" json:"reward-item-common" xml:"reward-item-common,attr"`
	RewardItemCommonCategory            AttractionrewardsummaryRewardItemCommonCategory `bns:"reward-item-common-category;repeat:24;max:0;default:none" json:"reward-item-common-category" xml:"reward-item-common-category,attr"`
	RewardItemCommonConditionType       AttractionrewardsummaryRewardItemCommonConditionType `bns:"reward-item-common-condition-type;repeat:24;max:0;default:all" json:"reward-item-common-condition-type" xml:"reward-item-common-condition-type,attr"`
	RewardItemNormal                    []string `bns:"reward-item-normal;repeat:24;max:0" json:"reward-item-normal" xml:"reward-item-normal,attr"`
	RewardItemNormalCategory            AttractionrewardsummaryRewardItemNormalCategory `bns:"reward-item-normal-category;repeat:24;max:0;default:none" json:"reward-item-normal-category" xml:"reward-item-normal-category,attr"`
	RewardItemNormalConditionType       AttractionrewardsummaryRewardItemNormalConditionType `bns:"reward-item-normal-condition-type;repeat:24;max:0;default:all" json:"reward-item-normal-condition-type" xml:"reward-item-normal-condition-type,attr"`
	RewardItemHard                      []string `bns:"reward-item-hard;repeat:24;max:0" json:"reward-item-hard" xml:"reward-item-hard,attr"`
	RewardItemHardCategory              AttractionrewardsummaryRewardItemHardCategory `bns:"reward-item-hard-category;repeat:24;max:0;default:none" json:"reward-item-hard-category" xml:"reward-item-hard-category,attr"`
	RewardItemHardConditionType         AttractionrewardsummaryRewardItemHardConditionType `bns:"reward-item-hard-condition-type;repeat:24;max:0;default:all" json:"reward-item-hard-condition-type" xml:"reward-item-hard-condition-type,attr"`
	RewardItemEasy                      []string `bns:"reward-item-easy;repeat:24;max:0" json:"reward-item-easy" xml:"reward-item-easy,attr"`
	RewardItemEasyCategory              AttractionrewardsummaryRewardItemEasyCategory `bns:"reward-item-easy-category;repeat:24;max:0;default:none" json:"reward-item-easy-category" xml:"reward-item-easy-category,attr"`
	RewardItemEasyConditionType         AttractionrewardsummaryRewardItemEasyConditionType `bns:"reward-item-easy-condition-type;repeat:24;max:0;default:all" json:"reward-item-easy-condition-type" xml:"reward-item-easy-condition-type,attr"`
	MainRewardItemNormal                []string `bns:"main-reward-item-normal;repeat:5;max:0" json:"main-reward-item-normal" xml:"main-reward-item-normal,attr"`
	MainRewardItemHard                  []string `bns:"main-reward-item-hard;repeat:5;max:0" json:"main-reward-item-hard" xml:"main-reward-item-hard,attr"`
	MainRewardItemEasy                  []string `bns:"main-reward-item-easy;repeat:5;max:0" json:"main-reward-item-easy" xml:"main-reward-item-easy,attr"`
	AdditionalRewardItem                []string `bns:"additional-reward-item;repeat:24;max:0" json:"additional-reward-item" xml:"additional-reward-item,attr"`
	AdditionalRewardItemCategory        AttractionrewardsummaryAdditionalRewardItemCategory `bns:"additional-reward-item-category;repeat:24;max:0;default:none" json:"additional-reward-item-category" xml:"additional-reward-item-category,attr"`
	AdditionalRewardItemConditionType   AttractionrewardsummaryAdditionalRewardItemConditionType `bns:"additional-reward-item-condition-type;repeat:24;max:0;default:all" json:"additional-reward-item-condition-type" xml:"additional-reward-item-condition-type,attr"`
	BonusRewardItemCommon               []string `bns:"bonus-reward-item-common;repeat:24;max:0" json:"bonus-reward-item-common" xml:"bonus-reward-item-common,attr"`
	BonusRewardItemCommonCategory       AttractionrewardsummaryBonusRewardItemCommonCategory `bns:"bonus-reward-item-common-category;repeat:24;max:0;default:none" json:"bonus-reward-item-common-category" xml:"bonus-reward-item-common-category,attr"`
	BonusRewardItemCommonConditionType  AttractionrewardsummaryBonusRewardItemCommonConditionType `bns:"bonus-reward-item-common-condition-type;repeat:24;max:0;default:all" json:"bonus-reward-item-common-condition-type" xml:"bonus-reward-item-common-condition-type,attr"`
	BonusRewardItemEasy                 []string `bns:"bonus-reward-item-easy;repeat:24;max:0" json:"bonus-reward-item-easy" xml:"bonus-reward-item-easy,attr"`
	BonusRewardItemEasyCategory         AttractionrewardsummaryBonusRewardItemEasyCategory `bns:"bonus-reward-item-easy-category;repeat:24;max:0;default:none" json:"bonus-reward-item-easy-category" xml:"bonus-reward-item-easy-category,attr"`
	BonusRewardItemEasyConditionType    AttractionrewardsummaryBonusRewardItemEasyConditionType `bns:"bonus-reward-item-easy-condition-type;repeat:24;max:0;default:all" json:"bonus-reward-item-easy-condition-type" xml:"bonus-reward-item-easy-condition-type,attr"`
	BonusRewardItemNormal               []string `bns:"bonus-reward-item-normal;repeat:24;max:0" json:"bonus-reward-item-normal" xml:"bonus-reward-item-normal,attr"`
	BonusRewardItemNormalCategory       AttractionrewardsummaryBonusRewardItemNormalCategory `bns:"bonus-reward-item-normal-category;repeat:24;max:0;default:none" json:"bonus-reward-item-normal-category" xml:"bonus-reward-item-normal-category,attr"`
	BonusRewardItemNormalConditionType  AttractionrewardsummaryBonusRewardItemNormalConditionType `bns:"bonus-reward-item-normal-condition-type;repeat:24;max:0;default:all" json:"bonus-reward-item-normal-condition-type" xml:"bonus-reward-item-normal-condition-type,attr"`
	BonusRewardItemHard                 []string `bns:"bonus-reward-item-hard;repeat:24;max:0" json:"bonus-reward-item-hard" xml:"bonus-reward-item-hard,attr"`
	BonusRewardItemHardCategory         AttractionrewardsummaryBonusRewardItemHardCategory `bns:"bonus-reward-item-hard-category;repeat:24;max:0;default:none" json:"bonus-reward-item-hard-category" xml:"bonus-reward-item-hard-category,attr"`
	BonusRewardItemHardConditionType    AttractionrewardsummaryBonusRewardItemHardConditionType `bns:"bonus-reward-item-hard-condition-type;repeat:24;max:0;default:all" json:"bonus-reward-item-hard-condition-type" xml:"bonus-reward-item-hard-condition-type,attr"`
	BonusRewardDifficultyType           AttractionrewardsummaryBonusRewardDifficultyType `bns:"bonus-reward-difficulty-type;repeat:3;max:0;default:none" json:"bonus-reward-difficulty-type" xml:"bonus-reward-difficulty-type,attr"`
	BonusRewardQuota                    []string `bns:"bonus-reward-quota;repeat:3;max:0" json:"bonus-reward-quota" xml:"bonus-reward-quota,attr"`
}

// 指定表名
func (Attractionrewardsummary) TableName() string {
	return "AttractionrewardsummaryData.xml"
}

// 指定版本
func (Attractionrewardsummary) TableVersion() string {
	return "2.0"
}


// AttractionrewardsummaryPublisher 枚举类型定义
type AttractionrewardsummaryPublisher string

const (
	AttractionrewardsummaryPublisher_NONE AttractionrewardsummaryPublisher = "NONE"
	AttractionrewardsummaryPublisher_NCK AttractionrewardsummaryPublisher = "NCK"
	AttractionrewardsummaryPublisher_NCA AttractionrewardsummaryPublisher = "NCA"
	AttractionrewardsummaryPublisher_NCJ AttractionrewardsummaryPublisher = "NCJ"
	AttractionrewardsummaryPublisher_NCT AttractionrewardsummaryPublisher = "NCT"
	AttractionrewardsummaryPublisher_INV AttractionrewardsummaryPublisher = "INV"
	AttractionrewardsummaryPublisher_TX AttractionrewardsummaryPublisher = "TX"
	AttractionrewardsummaryPublisher_NCK_NEO_GOLD AttractionrewardsummaryPublisher = "NCK_NEO_GOLD"
)

func (t *AttractionrewardsummaryPublisher) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryPublisher(string(text))
	return nil
}


// AttractionrewardsummaryRewardItemCommonCategory 枚举类型定义
type AttractionrewardsummaryRewardItemCommonCategory string

const (
	AttractionrewardsummaryRewardItemCommonCategory_NONE AttractionrewardsummaryRewardItemCommonCategory = "none"
	AttractionrewardsummaryRewardItemCommonCategory_COSTUME AttractionrewardsummaryRewardItemCommonCategory = "costume"
	AttractionrewardsummaryRewardItemCommonCategory_WEAPON AttractionrewardsummaryRewardItemCommonCategory = "weapon"
	AttractionrewardsummaryRewardItemCommonCategory_EQUIP_GEM AttractionrewardsummaryRewardItemCommonCategory = "equip-gem"
	AttractionrewardsummaryRewardItemCommonCategory_ACCESSORY AttractionrewardsummaryRewardItemCommonCategory = "accessory"
	AttractionrewardsummaryRewardItemCommonCategory_ETC AttractionrewardsummaryRewardItemCommonCategory = "etc"
)

func (t *AttractionrewardsummaryRewardItemCommonCategory) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryRewardItemCommonCategory(string(text))
	return nil
}


// AttractionrewardsummaryRewardItemCommonConditionType 枚举类型定义
type AttractionrewardsummaryRewardItemCommonConditionType string

const (
	AttractionrewardsummaryRewardItemCommonConditionType_NONE AttractionrewardsummaryRewardItemCommonConditionType = "none"
	AttractionrewardsummaryRewardItemCommonConditionType_ALL AttractionrewardsummaryRewardItemCommonConditionType = "all"
	AttractionrewardsummaryRewardItemCommonConditionType_WEAPON AttractionrewardsummaryRewardItemCommonConditionType = "weapon"
	AttractionrewardsummaryRewardItemCommonConditionType_SWORD AttractionrewardsummaryRewardItemCommonConditionType = "sword"
	AttractionrewardsummaryRewardItemCommonConditionType_BLADE_MASTER_SWORD AttractionrewardsummaryRewardItemCommonConditionType = "blade-master-sword"
	AttractionrewardsummaryRewardItemCommonConditionType_LYN_SWORD AttractionrewardsummaryRewardItemCommonConditionType = "lyn-sword"
	AttractionrewardsummaryRewardItemCommonConditionType_GAUNTLET AttractionrewardsummaryRewardItemCommonConditionType = "gauntlet"
	AttractionrewardsummaryRewardItemCommonConditionType_STAFF AttractionrewardsummaryRewardItemCommonConditionType = "staff"
	AttractionrewardsummaryRewardItemCommonConditionType_AURA_BANGLE AttractionrewardsummaryRewardItemCommonConditionType = "aura-bangle"
	AttractionrewardsummaryRewardItemCommonConditionType_DAGGER AttractionrewardsummaryRewardItemCommonConditionType = "dagger"
	AttractionrewardsummaryRewardItemCommonConditionType_AXE AttractionrewardsummaryRewardItemCommonConditionType = "axe"
	AttractionrewardsummaryRewardItemCommonConditionType_ACCESSORY AttractionrewardsummaryRewardItemCommonConditionType = "accessory"
	AttractionrewardsummaryRewardItemCommonConditionType_RING AttractionrewardsummaryRewardItemCommonConditionType = "ring"
	AttractionrewardsummaryRewardItemCommonConditionType_EARRING AttractionrewardsummaryRewardItemCommonConditionType = "earring"
	AttractionrewardsummaryRewardItemCommonConditionType_NECKLACE AttractionrewardsummaryRewardItemCommonConditionType = "necklace"
	AttractionrewardsummaryRewardItemCommonConditionType_BELT AttractionrewardsummaryRewardItemCommonConditionType = "belt"
	AttractionrewardsummaryRewardItemCommonConditionType_BRACELET AttractionrewardsummaryRewardItemCommonConditionType = "bracelet"
	AttractionrewardsummaryRewardItemCommonConditionType_SOUL AttractionrewardsummaryRewardItemCommonConditionType = "soul"
	AttractionrewardsummaryRewardItemCommonConditionType_ASSASSIN_DAGGER AttractionrewardsummaryRewardItemCommonConditionType = "assassin-dagger"
	AttractionrewardsummaryRewardItemCommonConditionType_WARLOCK_DAGGER AttractionrewardsummaryRewardItemCommonConditionType = "warlock-dagger"
	AttractionrewardsummaryRewardItemCommonConditionType_GEM_1 AttractionrewardsummaryRewardItemCommonConditionType = "gem-1"
	AttractionrewardsummaryRewardItemCommonConditionType_GEM_2 AttractionrewardsummaryRewardItemCommonConditionType = "gem-2"
	AttractionrewardsummaryRewardItemCommonConditionType_GEM_3 AttractionrewardsummaryRewardItemCommonConditionType = "gem-3"
	AttractionrewardsummaryRewardItemCommonConditionType_GEM_4 AttractionrewardsummaryRewardItemCommonConditionType = "gem-4"
	AttractionrewardsummaryRewardItemCommonConditionType_GEM_5 AttractionrewardsummaryRewardItemCommonConditionType = "gem-5"
	AttractionrewardsummaryRewardItemCommonConditionType_GEM_6 AttractionrewardsummaryRewardItemCommonConditionType = "gem-6"
	AttractionrewardsummaryRewardItemCommonConditionType_GEM_7 AttractionrewardsummaryRewardItemCommonConditionType = "gem-7"
	AttractionrewardsummaryRewardItemCommonConditionType_GEM_8 AttractionrewardsummaryRewardItemCommonConditionType = "gem-8"
	AttractionrewardsummaryRewardItemCommonConditionType_SOUL_2 AttractionrewardsummaryRewardItemCommonConditionType = "soul-2"
	AttractionrewardsummaryRewardItemCommonConditionType_GLOVES AttractionrewardsummaryRewardItemCommonConditionType = "gloves"
	AttractionrewardsummaryRewardItemCommonConditionType_PET_1 AttractionrewardsummaryRewardItemCommonConditionType = "pet-1"
	AttractionrewardsummaryRewardItemCommonConditionType_PET_2 AttractionrewardsummaryRewardItemCommonConditionType = "pet-2"
	AttractionrewardsummaryRewardItemCommonConditionType_KUNG_FU_FIGHTER_GAUNTLET AttractionrewardsummaryRewardItemCommonConditionType = "kung-fu-fighter-gauntlet"
	AttractionrewardsummaryRewardItemCommonConditionType_SOUL_FIGHTER_GAUNTLET AttractionrewardsummaryRewardItemCommonConditionType = "soul-fighter-gauntlet"
	AttractionrewardsummaryRewardItemCommonConditionType_SHOOTER_GUN AttractionrewardsummaryRewardItemCommonConditionType = "shooter-gun"
	AttractionrewardsummaryRewardItemCommonConditionType_RUNE_1 AttractionrewardsummaryRewardItemCommonConditionType = "rune-1"
	AttractionrewardsummaryRewardItemCommonConditionType_RUNE_2 AttractionrewardsummaryRewardItemCommonConditionType = "rune-2"
	AttractionrewardsummaryRewardItemCommonConditionType_WEAPON_ENCHANT_GEM AttractionrewardsummaryRewardItemCommonConditionType = "weapon-enchant-gem"
	AttractionrewardsummaryRewardItemCommonConditionType_WEAPON_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemCommonConditionType = "weapon-enchant-gem-1"
	AttractionrewardsummaryRewardItemCommonConditionType_WEAPON_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemCommonConditionType = "weapon-enchant-gem-2"
	AttractionrewardsummaryRewardItemCommonConditionType_GREAT_SWORD AttractionrewardsummaryRewardItemCommonConditionType = "great-sword"
	AttractionrewardsummaryRewardItemCommonConditionType_LONG_BOW AttractionrewardsummaryRewardItemCommonConditionType = "long-bow"
	AttractionrewardsummaryRewardItemCommonConditionType_SPEAR AttractionrewardsummaryRewardItemCommonConditionType = "spear"
	AttractionrewardsummaryRewardItemCommonConditionType_ORB AttractionrewardsummaryRewardItemCommonConditionType = "orb"
	AttractionrewardsummaryRewardItemCommonConditionType_DUAL_BLADE AttractionrewardsummaryRewardItemCommonConditionType = "dual-blade"
	AttractionrewardsummaryRewardItemCommonConditionType_NOVA AttractionrewardsummaryRewardItemCommonConditionType = "nova"
	AttractionrewardsummaryRewardItemCommonConditionType_BADGE_1 AttractionrewardsummaryRewardItemCommonConditionType = "badge-1"
	AttractionrewardsummaryRewardItemCommonConditionType_BADGE_2 AttractionrewardsummaryRewardItemCommonConditionType = "badge-2"
	AttractionrewardsummaryRewardItemCommonConditionType_BADGE_3 AttractionrewardsummaryRewardItemCommonConditionType = "badge-3"
	AttractionrewardsummaryRewardItemCommonConditionType_BADGE_APPEARANCE AttractionrewardsummaryRewardItemCommonConditionType = "badge-appearance"
	AttractionrewardsummaryRewardItemCommonConditionType_ACCESSORY_ENCHANT_GEM AttractionrewardsummaryRewardItemCommonConditionType = "accessory-enchant-gem"
	AttractionrewardsummaryRewardItemCommonConditionType_RING_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemCommonConditionType = "ring-enchant-gem-1"
	AttractionrewardsummaryRewardItemCommonConditionType_RING_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemCommonConditionType = "ring-enchant-gem-2"
	AttractionrewardsummaryRewardItemCommonConditionType_RING_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemCommonConditionType = "ring-enchant-gem-3"
	AttractionrewardsummaryRewardItemCommonConditionType_EARRING_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemCommonConditionType = "earring-enchant-gem-1"
	AttractionrewardsummaryRewardItemCommonConditionType_EARRING_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemCommonConditionType = "earring-enchant-gem-2"
	AttractionrewardsummaryRewardItemCommonConditionType_EARRING_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemCommonConditionType = "earring-enchant-gem-3"
	AttractionrewardsummaryRewardItemCommonConditionType_NECKLACE_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemCommonConditionType = "necklace-enchant-gem-1"
	AttractionrewardsummaryRewardItemCommonConditionType_NECKLACE_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemCommonConditionType = "necklace-enchant-gem-2"
	AttractionrewardsummaryRewardItemCommonConditionType_NECKLACE_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemCommonConditionType = "necklace-enchant-gem-3"
	AttractionrewardsummaryRewardItemCommonConditionType_BELT_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemCommonConditionType = "belt-enchant-gem-1"
	AttractionrewardsummaryRewardItemCommonConditionType_BELT_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemCommonConditionType = "belt-enchant-gem-2"
	AttractionrewardsummaryRewardItemCommonConditionType_BELT_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemCommonConditionType = "belt-enchant-gem-3"
	AttractionrewardsummaryRewardItemCommonConditionType_BRACELET_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemCommonConditionType = "bracelet-enchant-gem-1"
	AttractionrewardsummaryRewardItemCommonConditionType_BRACELET_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemCommonConditionType = "bracelet-enchant-gem-2"
	AttractionrewardsummaryRewardItemCommonConditionType_BRACELET_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemCommonConditionType = "bracelet-enchant-gem-3"
	AttractionrewardsummaryRewardItemCommonConditionType_GLOVES_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemCommonConditionType = "gloves-enchant-gem-1"
	AttractionrewardsummaryRewardItemCommonConditionType_GLOVES_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemCommonConditionType = "gloves-enchant-gem-2"
	AttractionrewardsummaryRewardItemCommonConditionType_GLOVES_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemCommonConditionType = "gloves-enchant-gem-3"
	AttractionrewardsummaryRewardItemCommonConditionType_INSTRUMENT AttractionrewardsummaryRewardItemCommonConditionType = "instrument"
	AttractionrewardsummaryRewardItemCommonConditionType_ARMLET_1 AttractionrewardsummaryRewardItemCommonConditionType = "armlet-1"
	AttractionrewardsummaryRewardItemCommonConditionType_ARMLET_2 AttractionrewardsummaryRewardItemCommonConditionType = "armlet-2"
)

func (t *AttractionrewardsummaryRewardItemCommonConditionType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryRewardItemCommonConditionType(string(text))
	return nil
}


// AttractionrewardsummaryRewardItemNormalCategory 枚举类型定义
type AttractionrewardsummaryRewardItemNormalCategory string

const (
	AttractionrewardsummaryRewardItemNormalCategory_NONE AttractionrewardsummaryRewardItemNormalCategory = "none"
	AttractionrewardsummaryRewardItemNormalCategory_COSTUME AttractionrewardsummaryRewardItemNormalCategory = "costume"
	AttractionrewardsummaryRewardItemNormalCategory_WEAPON AttractionrewardsummaryRewardItemNormalCategory = "weapon"
	AttractionrewardsummaryRewardItemNormalCategory_EQUIP_GEM AttractionrewardsummaryRewardItemNormalCategory = "equip-gem"
	AttractionrewardsummaryRewardItemNormalCategory_ACCESSORY AttractionrewardsummaryRewardItemNormalCategory = "accessory"
	AttractionrewardsummaryRewardItemNormalCategory_ETC AttractionrewardsummaryRewardItemNormalCategory = "etc"
)

func (t *AttractionrewardsummaryRewardItemNormalCategory) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryRewardItemNormalCategory(string(text))
	return nil
}


// AttractionrewardsummaryRewardItemNormalConditionType 枚举类型定义
type AttractionrewardsummaryRewardItemNormalConditionType string

const (
	AttractionrewardsummaryRewardItemNormalConditionType_NONE AttractionrewardsummaryRewardItemNormalConditionType = "none"
	AttractionrewardsummaryRewardItemNormalConditionType_ALL AttractionrewardsummaryRewardItemNormalConditionType = "all"
	AttractionrewardsummaryRewardItemNormalConditionType_WEAPON AttractionrewardsummaryRewardItemNormalConditionType = "weapon"
	AttractionrewardsummaryRewardItemNormalConditionType_SWORD AttractionrewardsummaryRewardItemNormalConditionType = "sword"
	AttractionrewardsummaryRewardItemNormalConditionType_BLADE_MASTER_SWORD AttractionrewardsummaryRewardItemNormalConditionType = "blade-master-sword"
	AttractionrewardsummaryRewardItemNormalConditionType_LYN_SWORD AttractionrewardsummaryRewardItemNormalConditionType = "lyn-sword"
	AttractionrewardsummaryRewardItemNormalConditionType_GAUNTLET AttractionrewardsummaryRewardItemNormalConditionType = "gauntlet"
	AttractionrewardsummaryRewardItemNormalConditionType_STAFF AttractionrewardsummaryRewardItemNormalConditionType = "staff"
	AttractionrewardsummaryRewardItemNormalConditionType_AURA_BANGLE AttractionrewardsummaryRewardItemNormalConditionType = "aura-bangle"
	AttractionrewardsummaryRewardItemNormalConditionType_DAGGER AttractionrewardsummaryRewardItemNormalConditionType = "dagger"
	AttractionrewardsummaryRewardItemNormalConditionType_AXE AttractionrewardsummaryRewardItemNormalConditionType = "axe"
	AttractionrewardsummaryRewardItemNormalConditionType_ACCESSORY AttractionrewardsummaryRewardItemNormalConditionType = "accessory"
	AttractionrewardsummaryRewardItemNormalConditionType_RING AttractionrewardsummaryRewardItemNormalConditionType = "ring"
	AttractionrewardsummaryRewardItemNormalConditionType_EARRING AttractionrewardsummaryRewardItemNormalConditionType = "earring"
	AttractionrewardsummaryRewardItemNormalConditionType_NECKLACE AttractionrewardsummaryRewardItemNormalConditionType = "necklace"
	AttractionrewardsummaryRewardItemNormalConditionType_BELT AttractionrewardsummaryRewardItemNormalConditionType = "belt"
	AttractionrewardsummaryRewardItemNormalConditionType_BRACELET AttractionrewardsummaryRewardItemNormalConditionType = "bracelet"
	AttractionrewardsummaryRewardItemNormalConditionType_SOUL AttractionrewardsummaryRewardItemNormalConditionType = "soul"
	AttractionrewardsummaryRewardItemNormalConditionType_ASSASSIN_DAGGER AttractionrewardsummaryRewardItemNormalConditionType = "assassin-dagger"
	AttractionrewardsummaryRewardItemNormalConditionType_WARLOCK_DAGGER AttractionrewardsummaryRewardItemNormalConditionType = "warlock-dagger"
	AttractionrewardsummaryRewardItemNormalConditionType_GEM_1 AttractionrewardsummaryRewardItemNormalConditionType = "gem-1"
	AttractionrewardsummaryRewardItemNormalConditionType_GEM_2 AttractionrewardsummaryRewardItemNormalConditionType = "gem-2"
	AttractionrewardsummaryRewardItemNormalConditionType_GEM_3 AttractionrewardsummaryRewardItemNormalConditionType = "gem-3"
	AttractionrewardsummaryRewardItemNormalConditionType_GEM_4 AttractionrewardsummaryRewardItemNormalConditionType = "gem-4"
	AttractionrewardsummaryRewardItemNormalConditionType_GEM_5 AttractionrewardsummaryRewardItemNormalConditionType = "gem-5"
	AttractionrewardsummaryRewardItemNormalConditionType_GEM_6 AttractionrewardsummaryRewardItemNormalConditionType = "gem-6"
	AttractionrewardsummaryRewardItemNormalConditionType_GEM_7 AttractionrewardsummaryRewardItemNormalConditionType = "gem-7"
	AttractionrewardsummaryRewardItemNormalConditionType_GEM_8 AttractionrewardsummaryRewardItemNormalConditionType = "gem-8"
	AttractionrewardsummaryRewardItemNormalConditionType_SOUL_2 AttractionrewardsummaryRewardItemNormalConditionType = "soul-2"
	AttractionrewardsummaryRewardItemNormalConditionType_GLOVES AttractionrewardsummaryRewardItemNormalConditionType = "gloves"
	AttractionrewardsummaryRewardItemNormalConditionType_PET_1 AttractionrewardsummaryRewardItemNormalConditionType = "pet-1"
	AttractionrewardsummaryRewardItemNormalConditionType_PET_2 AttractionrewardsummaryRewardItemNormalConditionType = "pet-2"
	AttractionrewardsummaryRewardItemNormalConditionType_KUNG_FU_FIGHTER_GAUNTLET AttractionrewardsummaryRewardItemNormalConditionType = "kung-fu-fighter-gauntlet"
	AttractionrewardsummaryRewardItemNormalConditionType_SOUL_FIGHTER_GAUNTLET AttractionrewardsummaryRewardItemNormalConditionType = "soul-fighter-gauntlet"
	AttractionrewardsummaryRewardItemNormalConditionType_SHOOTER_GUN AttractionrewardsummaryRewardItemNormalConditionType = "shooter-gun"
	AttractionrewardsummaryRewardItemNormalConditionType_RUNE_1 AttractionrewardsummaryRewardItemNormalConditionType = "rune-1"
	AttractionrewardsummaryRewardItemNormalConditionType_RUNE_2 AttractionrewardsummaryRewardItemNormalConditionType = "rune-2"
	AttractionrewardsummaryRewardItemNormalConditionType_WEAPON_ENCHANT_GEM AttractionrewardsummaryRewardItemNormalConditionType = "weapon-enchant-gem"
	AttractionrewardsummaryRewardItemNormalConditionType_WEAPON_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemNormalConditionType = "weapon-enchant-gem-1"
	AttractionrewardsummaryRewardItemNormalConditionType_WEAPON_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemNormalConditionType = "weapon-enchant-gem-2"
	AttractionrewardsummaryRewardItemNormalConditionType_GREAT_SWORD AttractionrewardsummaryRewardItemNormalConditionType = "great-sword"
	AttractionrewardsummaryRewardItemNormalConditionType_LONG_BOW AttractionrewardsummaryRewardItemNormalConditionType = "long-bow"
	AttractionrewardsummaryRewardItemNormalConditionType_SPEAR AttractionrewardsummaryRewardItemNormalConditionType = "spear"
	AttractionrewardsummaryRewardItemNormalConditionType_ORB AttractionrewardsummaryRewardItemNormalConditionType = "orb"
	AttractionrewardsummaryRewardItemNormalConditionType_DUAL_BLADE AttractionrewardsummaryRewardItemNormalConditionType = "dual-blade"
	AttractionrewardsummaryRewardItemNormalConditionType_NOVA AttractionrewardsummaryRewardItemNormalConditionType = "nova"
	AttractionrewardsummaryRewardItemNormalConditionType_BADGE_1 AttractionrewardsummaryRewardItemNormalConditionType = "badge-1"
	AttractionrewardsummaryRewardItemNormalConditionType_BADGE_2 AttractionrewardsummaryRewardItemNormalConditionType = "badge-2"
	AttractionrewardsummaryRewardItemNormalConditionType_BADGE_3 AttractionrewardsummaryRewardItemNormalConditionType = "badge-3"
	AttractionrewardsummaryRewardItemNormalConditionType_BADGE_APPEARANCE AttractionrewardsummaryRewardItemNormalConditionType = "badge-appearance"
	AttractionrewardsummaryRewardItemNormalConditionType_ACCESSORY_ENCHANT_GEM AttractionrewardsummaryRewardItemNormalConditionType = "accessory-enchant-gem"
	AttractionrewardsummaryRewardItemNormalConditionType_RING_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemNormalConditionType = "ring-enchant-gem-1"
	AttractionrewardsummaryRewardItemNormalConditionType_RING_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemNormalConditionType = "ring-enchant-gem-2"
	AttractionrewardsummaryRewardItemNormalConditionType_RING_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemNormalConditionType = "ring-enchant-gem-3"
	AttractionrewardsummaryRewardItemNormalConditionType_EARRING_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemNormalConditionType = "earring-enchant-gem-1"
	AttractionrewardsummaryRewardItemNormalConditionType_EARRING_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemNormalConditionType = "earring-enchant-gem-2"
	AttractionrewardsummaryRewardItemNormalConditionType_EARRING_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemNormalConditionType = "earring-enchant-gem-3"
	AttractionrewardsummaryRewardItemNormalConditionType_NECKLACE_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemNormalConditionType = "necklace-enchant-gem-1"
	AttractionrewardsummaryRewardItemNormalConditionType_NECKLACE_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemNormalConditionType = "necklace-enchant-gem-2"
	AttractionrewardsummaryRewardItemNormalConditionType_NECKLACE_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemNormalConditionType = "necklace-enchant-gem-3"
	AttractionrewardsummaryRewardItemNormalConditionType_BELT_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemNormalConditionType = "belt-enchant-gem-1"
	AttractionrewardsummaryRewardItemNormalConditionType_BELT_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemNormalConditionType = "belt-enchant-gem-2"
	AttractionrewardsummaryRewardItemNormalConditionType_BELT_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemNormalConditionType = "belt-enchant-gem-3"
	AttractionrewardsummaryRewardItemNormalConditionType_BRACELET_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemNormalConditionType = "bracelet-enchant-gem-1"
	AttractionrewardsummaryRewardItemNormalConditionType_BRACELET_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemNormalConditionType = "bracelet-enchant-gem-2"
	AttractionrewardsummaryRewardItemNormalConditionType_BRACELET_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemNormalConditionType = "bracelet-enchant-gem-3"
	AttractionrewardsummaryRewardItemNormalConditionType_GLOVES_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemNormalConditionType = "gloves-enchant-gem-1"
	AttractionrewardsummaryRewardItemNormalConditionType_GLOVES_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemNormalConditionType = "gloves-enchant-gem-2"
	AttractionrewardsummaryRewardItemNormalConditionType_GLOVES_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemNormalConditionType = "gloves-enchant-gem-3"
	AttractionrewardsummaryRewardItemNormalConditionType_INSTRUMENT AttractionrewardsummaryRewardItemNormalConditionType = "instrument"
	AttractionrewardsummaryRewardItemNormalConditionType_ARMLET_1 AttractionrewardsummaryRewardItemNormalConditionType = "armlet-1"
	AttractionrewardsummaryRewardItemNormalConditionType_ARMLET_2 AttractionrewardsummaryRewardItemNormalConditionType = "armlet-2"
)

func (t *AttractionrewardsummaryRewardItemNormalConditionType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryRewardItemNormalConditionType(string(text))
	return nil
}


// AttractionrewardsummaryRewardItemHardCategory 枚举类型定义
type AttractionrewardsummaryRewardItemHardCategory string

const (
	AttractionrewardsummaryRewardItemHardCategory_NONE AttractionrewardsummaryRewardItemHardCategory = "none"
	AttractionrewardsummaryRewardItemHardCategory_COSTUME AttractionrewardsummaryRewardItemHardCategory = "costume"
	AttractionrewardsummaryRewardItemHardCategory_WEAPON AttractionrewardsummaryRewardItemHardCategory = "weapon"
	AttractionrewardsummaryRewardItemHardCategory_EQUIP_GEM AttractionrewardsummaryRewardItemHardCategory = "equip-gem"
	AttractionrewardsummaryRewardItemHardCategory_ACCESSORY AttractionrewardsummaryRewardItemHardCategory = "accessory"
	AttractionrewardsummaryRewardItemHardCategory_ETC AttractionrewardsummaryRewardItemHardCategory = "etc"
)

func (t *AttractionrewardsummaryRewardItemHardCategory) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryRewardItemHardCategory(string(text))
	return nil
}


// AttractionrewardsummaryRewardItemHardConditionType 枚举类型定义
type AttractionrewardsummaryRewardItemHardConditionType string

const (
	AttractionrewardsummaryRewardItemHardConditionType_NONE AttractionrewardsummaryRewardItemHardConditionType = "none"
	AttractionrewardsummaryRewardItemHardConditionType_ALL AttractionrewardsummaryRewardItemHardConditionType = "all"
	AttractionrewardsummaryRewardItemHardConditionType_WEAPON AttractionrewardsummaryRewardItemHardConditionType = "weapon"
	AttractionrewardsummaryRewardItemHardConditionType_SWORD AttractionrewardsummaryRewardItemHardConditionType = "sword"
	AttractionrewardsummaryRewardItemHardConditionType_BLADE_MASTER_SWORD AttractionrewardsummaryRewardItemHardConditionType = "blade-master-sword"
	AttractionrewardsummaryRewardItemHardConditionType_LYN_SWORD AttractionrewardsummaryRewardItemHardConditionType = "lyn-sword"
	AttractionrewardsummaryRewardItemHardConditionType_GAUNTLET AttractionrewardsummaryRewardItemHardConditionType = "gauntlet"
	AttractionrewardsummaryRewardItemHardConditionType_STAFF AttractionrewardsummaryRewardItemHardConditionType = "staff"
	AttractionrewardsummaryRewardItemHardConditionType_AURA_BANGLE AttractionrewardsummaryRewardItemHardConditionType = "aura-bangle"
	AttractionrewardsummaryRewardItemHardConditionType_DAGGER AttractionrewardsummaryRewardItemHardConditionType = "dagger"
	AttractionrewardsummaryRewardItemHardConditionType_AXE AttractionrewardsummaryRewardItemHardConditionType = "axe"
	AttractionrewardsummaryRewardItemHardConditionType_ACCESSORY AttractionrewardsummaryRewardItemHardConditionType = "accessory"
	AttractionrewardsummaryRewardItemHardConditionType_RING AttractionrewardsummaryRewardItemHardConditionType = "ring"
	AttractionrewardsummaryRewardItemHardConditionType_EARRING AttractionrewardsummaryRewardItemHardConditionType = "earring"
	AttractionrewardsummaryRewardItemHardConditionType_NECKLACE AttractionrewardsummaryRewardItemHardConditionType = "necklace"
	AttractionrewardsummaryRewardItemHardConditionType_BELT AttractionrewardsummaryRewardItemHardConditionType = "belt"
	AttractionrewardsummaryRewardItemHardConditionType_BRACELET AttractionrewardsummaryRewardItemHardConditionType = "bracelet"
	AttractionrewardsummaryRewardItemHardConditionType_SOUL AttractionrewardsummaryRewardItemHardConditionType = "soul"
	AttractionrewardsummaryRewardItemHardConditionType_ASSASSIN_DAGGER AttractionrewardsummaryRewardItemHardConditionType = "assassin-dagger"
	AttractionrewardsummaryRewardItemHardConditionType_WARLOCK_DAGGER AttractionrewardsummaryRewardItemHardConditionType = "warlock-dagger"
	AttractionrewardsummaryRewardItemHardConditionType_GEM_1 AttractionrewardsummaryRewardItemHardConditionType = "gem-1"
	AttractionrewardsummaryRewardItemHardConditionType_GEM_2 AttractionrewardsummaryRewardItemHardConditionType = "gem-2"
	AttractionrewardsummaryRewardItemHardConditionType_GEM_3 AttractionrewardsummaryRewardItemHardConditionType = "gem-3"
	AttractionrewardsummaryRewardItemHardConditionType_GEM_4 AttractionrewardsummaryRewardItemHardConditionType = "gem-4"
	AttractionrewardsummaryRewardItemHardConditionType_GEM_5 AttractionrewardsummaryRewardItemHardConditionType = "gem-5"
	AttractionrewardsummaryRewardItemHardConditionType_GEM_6 AttractionrewardsummaryRewardItemHardConditionType = "gem-6"
	AttractionrewardsummaryRewardItemHardConditionType_GEM_7 AttractionrewardsummaryRewardItemHardConditionType = "gem-7"
	AttractionrewardsummaryRewardItemHardConditionType_GEM_8 AttractionrewardsummaryRewardItemHardConditionType = "gem-8"
	AttractionrewardsummaryRewardItemHardConditionType_SOUL_2 AttractionrewardsummaryRewardItemHardConditionType = "soul-2"
	AttractionrewardsummaryRewardItemHardConditionType_GLOVES AttractionrewardsummaryRewardItemHardConditionType = "gloves"
	AttractionrewardsummaryRewardItemHardConditionType_PET_1 AttractionrewardsummaryRewardItemHardConditionType = "pet-1"
	AttractionrewardsummaryRewardItemHardConditionType_PET_2 AttractionrewardsummaryRewardItemHardConditionType = "pet-2"
	AttractionrewardsummaryRewardItemHardConditionType_KUNG_FU_FIGHTER_GAUNTLET AttractionrewardsummaryRewardItemHardConditionType = "kung-fu-fighter-gauntlet"
	AttractionrewardsummaryRewardItemHardConditionType_SOUL_FIGHTER_GAUNTLET AttractionrewardsummaryRewardItemHardConditionType = "soul-fighter-gauntlet"
	AttractionrewardsummaryRewardItemHardConditionType_SHOOTER_GUN AttractionrewardsummaryRewardItemHardConditionType = "shooter-gun"
	AttractionrewardsummaryRewardItemHardConditionType_RUNE_1 AttractionrewardsummaryRewardItemHardConditionType = "rune-1"
	AttractionrewardsummaryRewardItemHardConditionType_RUNE_2 AttractionrewardsummaryRewardItemHardConditionType = "rune-2"
	AttractionrewardsummaryRewardItemHardConditionType_WEAPON_ENCHANT_GEM AttractionrewardsummaryRewardItemHardConditionType = "weapon-enchant-gem"
	AttractionrewardsummaryRewardItemHardConditionType_WEAPON_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemHardConditionType = "weapon-enchant-gem-1"
	AttractionrewardsummaryRewardItemHardConditionType_WEAPON_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemHardConditionType = "weapon-enchant-gem-2"
	AttractionrewardsummaryRewardItemHardConditionType_GREAT_SWORD AttractionrewardsummaryRewardItemHardConditionType = "great-sword"
	AttractionrewardsummaryRewardItemHardConditionType_LONG_BOW AttractionrewardsummaryRewardItemHardConditionType = "long-bow"
	AttractionrewardsummaryRewardItemHardConditionType_SPEAR AttractionrewardsummaryRewardItemHardConditionType = "spear"
	AttractionrewardsummaryRewardItemHardConditionType_ORB AttractionrewardsummaryRewardItemHardConditionType = "orb"
	AttractionrewardsummaryRewardItemHardConditionType_DUAL_BLADE AttractionrewardsummaryRewardItemHardConditionType = "dual-blade"
	AttractionrewardsummaryRewardItemHardConditionType_NOVA AttractionrewardsummaryRewardItemHardConditionType = "nova"
	AttractionrewardsummaryRewardItemHardConditionType_BADGE_1 AttractionrewardsummaryRewardItemHardConditionType = "badge-1"
	AttractionrewardsummaryRewardItemHardConditionType_BADGE_2 AttractionrewardsummaryRewardItemHardConditionType = "badge-2"
	AttractionrewardsummaryRewardItemHardConditionType_BADGE_3 AttractionrewardsummaryRewardItemHardConditionType = "badge-3"
	AttractionrewardsummaryRewardItemHardConditionType_BADGE_APPEARANCE AttractionrewardsummaryRewardItemHardConditionType = "badge-appearance"
	AttractionrewardsummaryRewardItemHardConditionType_ACCESSORY_ENCHANT_GEM AttractionrewardsummaryRewardItemHardConditionType = "accessory-enchant-gem"
	AttractionrewardsummaryRewardItemHardConditionType_RING_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemHardConditionType = "ring-enchant-gem-1"
	AttractionrewardsummaryRewardItemHardConditionType_RING_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemHardConditionType = "ring-enchant-gem-2"
	AttractionrewardsummaryRewardItemHardConditionType_RING_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemHardConditionType = "ring-enchant-gem-3"
	AttractionrewardsummaryRewardItemHardConditionType_EARRING_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemHardConditionType = "earring-enchant-gem-1"
	AttractionrewardsummaryRewardItemHardConditionType_EARRING_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemHardConditionType = "earring-enchant-gem-2"
	AttractionrewardsummaryRewardItemHardConditionType_EARRING_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemHardConditionType = "earring-enchant-gem-3"
	AttractionrewardsummaryRewardItemHardConditionType_NECKLACE_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemHardConditionType = "necklace-enchant-gem-1"
	AttractionrewardsummaryRewardItemHardConditionType_NECKLACE_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemHardConditionType = "necklace-enchant-gem-2"
	AttractionrewardsummaryRewardItemHardConditionType_NECKLACE_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemHardConditionType = "necklace-enchant-gem-3"
	AttractionrewardsummaryRewardItemHardConditionType_BELT_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemHardConditionType = "belt-enchant-gem-1"
	AttractionrewardsummaryRewardItemHardConditionType_BELT_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemHardConditionType = "belt-enchant-gem-2"
	AttractionrewardsummaryRewardItemHardConditionType_BELT_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemHardConditionType = "belt-enchant-gem-3"
	AttractionrewardsummaryRewardItemHardConditionType_BRACELET_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemHardConditionType = "bracelet-enchant-gem-1"
	AttractionrewardsummaryRewardItemHardConditionType_BRACELET_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemHardConditionType = "bracelet-enchant-gem-2"
	AttractionrewardsummaryRewardItemHardConditionType_BRACELET_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemHardConditionType = "bracelet-enchant-gem-3"
	AttractionrewardsummaryRewardItemHardConditionType_GLOVES_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemHardConditionType = "gloves-enchant-gem-1"
	AttractionrewardsummaryRewardItemHardConditionType_GLOVES_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemHardConditionType = "gloves-enchant-gem-2"
	AttractionrewardsummaryRewardItemHardConditionType_GLOVES_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemHardConditionType = "gloves-enchant-gem-3"
	AttractionrewardsummaryRewardItemHardConditionType_INSTRUMENT AttractionrewardsummaryRewardItemHardConditionType = "instrument"
	AttractionrewardsummaryRewardItemHardConditionType_ARMLET_1 AttractionrewardsummaryRewardItemHardConditionType = "armlet-1"
	AttractionrewardsummaryRewardItemHardConditionType_ARMLET_2 AttractionrewardsummaryRewardItemHardConditionType = "armlet-2"
)

func (t *AttractionrewardsummaryRewardItemHardConditionType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryRewardItemHardConditionType(string(text))
	return nil
}


// AttractionrewardsummaryRewardItemEasyCategory 枚举类型定义
type AttractionrewardsummaryRewardItemEasyCategory string

const (
	AttractionrewardsummaryRewardItemEasyCategory_NONE AttractionrewardsummaryRewardItemEasyCategory = "none"
	AttractionrewardsummaryRewardItemEasyCategory_COSTUME AttractionrewardsummaryRewardItemEasyCategory = "costume"
	AttractionrewardsummaryRewardItemEasyCategory_WEAPON AttractionrewardsummaryRewardItemEasyCategory = "weapon"
	AttractionrewardsummaryRewardItemEasyCategory_EQUIP_GEM AttractionrewardsummaryRewardItemEasyCategory = "equip-gem"
	AttractionrewardsummaryRewardItemEasyCategory_ACCESSORY AttractionrewardsummaryRewardItemEasyCategory = "accessory"
	AttractionrewardsummaryRewardItemEasyCategory_ETC AttractionrewardsummaryRewardItemEasyCategory = "etc"
)

func (t *AttractionrewardsummaryRewardItemEasyCategory) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryRewardItemEasyCategory(string(text))
	return nil
}


// AttractionrewardsummaryRewardItemEasyConditionType 枚举类型定义
type AttractionrewardsummaryRewardItemEasyConditionType string

const (
	AttractionrewardsummaryRewardItemEasyConditionType_NONE AttractionrewardsummaryRewardItemEasyConditionType = "none"
	AttractionrewardsummaryRewardItemEasyConditionType_ALL AttractionrewardsummaryRewardItemEasyConditionType = "all"
	AttractionrewardsummaryRewardItemEasyConditionType_WEAPON AttractionrewardsummaryRewardItemEasyConditionType = "weapon"
	AttractionrewardsummaryRewardItemEasyConditionType_SWORD AttractionrewardsummaryRewardItemEasyConditionType = "sword"
	AttractionrewardsummaryRewardItemEasyConditionType_BLADE_MASTER_SWORD AttractionrewardsummaryRewardItemEasyConditionType = "blade-master-sword"
	AttractionrewardsummaryRewardItemEasyConditionType_LYN_SWORD AttractionrewardsummaryRewardItemEasyConditionType = "lyn-sword"
	AttractionrewardsummaryRewardItemEasyConditionType_GAUNTLET AttractionrewardsummaryRewardItemEasyConditionType = "gauntlet"
	AttractionrewardsummaryRewardItemEasyConditionType_STAFF AttractionrewardsummaryRewardItemEasyConditionType = "staff"
	AttractionrewardsummaryRewardItemEasyConditionType_AURA_BANGLE AttractionrewardsummaryRewardItemEasyConditionType = "aura-bangle"
	AttractionrewardsummaryRewardItemEasyConditionType_DAGGER AttractionrewardsummaryRewardItemEasyConditionType = "dagger"
	AttractionrewardsummaryRewardItemEasyConditionType_AXE AttractionrewardsummaryRewardItemEasyConditionType = "axe"
	AttractionrewardsummaryRewardItemEasyConditionType_ACCESSORY AttractionrewardsummaryRewardItemEasyConditionType = "accessory"
	AttractionrewardsummaryRewardItemEasyConditionType_RING AttractionrewardsummaryRewardItemEasyConditionType = "ring"
	AttractionrewardsummaryRewardItemEasyConditionType_EARRING AttractionrewardsummaryRewardItemEasyConditionType = "earring"
	AttractionrewardsummaryRewardItemEasyConditionType_NECKLACE AttractionrewardsummaryRewardItemEasyConditionType = "necklace"
	AttractionrewardsummaryRewardItemEasyConditionType_BELT AttractionrewardsummaryRewardItemEasyConditionType = "belt"
	AttractionrewardsummaryRewardItemEasyConditionType_BRACELET AttractionrewardsummaryRewardItemEasyConditionType = "bracelet"
	AttractionrewardsummaryRewardItemEasyConditionType_SOUL AttractionrewardsummaryRewardItemEasyConditionType = "soul"
	AttractionrewardsummaryRewardItemEasyConditionType_ASSASSIN_DAGGER AttractionrewardsummaryRewardItemEasyConditionType = "assassin-dagger"
	AttractionrewardsummaryRewardItemEasyConditionType_WARLOCK_DAGGER AttractionrewardsummaryRewardItemEasyConditionType = "warlock-dagger"
	AttractionrewardsummaryRewardItemEasyConditionType_GEM_1 AttractionrewardsummaryRewardItemEasyConditionType = "gem-1"
	AttractionrewardsummaryRewardItemEasyConditionType_GEM_2 AttractionrewardsummaryRewardItemEasyConditionType = "gem-2"
	AttractionrewardsummaryRewardItemEasyConditionType_GEM_3 AttractionrewardsummaryRewardItemEasyConditionType = "gem-3"
	AttractionrewardsummaryRewardItemEasyConditionType_GEM_4 AttractionrewardsummaryRewardItemEasyConditionType = "gem-4"
	AttractionrewardsummaryRewardItemEasyConditionType_GEM_5 AttractionrewardsummaryRewardItemEasyConditionType = "gem-5"
	AttractionrewardsummaryRewardItemEasyConditionType_GEM_6 AttractionrewardsummaryRewardItemEasyConditionType = "gem-6"
	AttractionrewardsummaryRewardItemEasyConditionType_GEM_7 AttractionrewardsummaryRewardItemEasyConditionType = "gem-7"
	AttractionrewardsummaryRewardItemEasyConditionType_GEM_8 AttractionrewardsummaryRewardItemEasyConditionType = "gem-8"
	AttractionrewardsummaryRewardItemEasyConditionType_SOUL_2 AttractionrewardsummaryRewardItemEasyConditionType = "soul-2"
	AttractionrewardsummaryRewardItemEasyConditionType_GLOVES AttractionrewardsummaryRewardItemEasyConditionType = "gloves"
	AttractionrewardsummaryRewardItemEasyConditionType_PET_1 AttractionrewardsummaryRewardItemEasyConditionType = "pet-1"
	AttractionrewardsummaryRewardItemEasyConditionType_PET_2 AttractionrewardsummaryRewardItemEasyConditionType = "pet-2"
	AttractionrewardsummaryRewardItemEasyConditionType_KUNG_FU_FIGHTER_GAUNTLET AttractionrewardsummaryRewardItemEasyConditionType = "kung-fu-fighter-gauntlet"
	AttractionrewardsummaryRewardItemEasyConditionType_SOUL_FIGHTER_GAUNTLET AttractionrewardsummaryRewardItemEasyConditionType = "soul-fighter-gauntlet"
	AttractionrewardsummaryRewardItemEasyConditionType_SHOOTER_GUN AttractionrewardsummaryRewardItemEasyConditionType = "shooter-gun"
	AttractionrewardsummaryRewardItemEasyConditionType_RUNE_1 AttractionrewardsummaryRewardItemEasyConditionType = "rune-1"
	AttractionrewardsummaryRewardItemEasyConditionType_RUNE_2 AttractionrewardsummaryRewardItemEasyConditionType = "rune-2"
	AttractionrewardsummaryRewardItemEasyConditionType_WEAPON_ENCHANT_GEM AttractionrewardsummaryRewardItemEasyConditionType = "weapon-enchant-gem"
	AttractionrewardsummaryRewardItemEasyConditionType_WEAPON_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemEasyConditionType = "weapon-enchant-gem-1"
	AttractionrewardsummaryRewardItemEasyConditionType_WEAPON_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemEasyConditionType = "weapon-enchant-gem-2"
	AttractionrewardsummaryRewardItemEasyConditionType_GREAT_SWORD AttractionrewardsummaryRewardItemEasyConditionType = "great-sword"
	AttractionrewardsummaryRewardItemEasyConditionType_LONG_BOW AttractionrewardsummaryRewardItemEasyConditionType = "long-bow"
	AttractionrewardsummaryRewardItemEasyConditionType_SPEAR AttractionrewardsummaryRewardItemEasyConditionType = "spear"
	AttractionrewardsummaryRewardItemEasyConditionType_ORB AttractionrewardsummaryRewardItemEasyConditionType = "orb"
	AttractionrewardsummaryRewardItemEasyConditionType_DUAL_BLADE AttractionrewardsummaryRewardItemEasyConditionType = "dual-blade"
	AttractionrewardsummaryRewardItemEasyConditionType_NOVA AttractionrewardsummaryRewardItemEasyConditionType = "nova"
	AttractionrewardsummaryRewardItemEasyConditionType_BADGE_1 AttractionrewardsummaryRewardItemEasyConditionType = "badge-1"
	AttractionrewardsummaryRewardItemEasyConditionType_BADGE_2 AttractionrewardsummaryRewardItemEasyConditionType = "badge-2"
	AttractionrewardsummaryRewardItemEasyConditionType_BADGE_3 AttractionrewardsummaryRewardItemEasyConditionType = "badge-3"
	AttractionrewardsummaryRewardItemEasyConditionType_BADGE_APPEARANCE AttractionrewardsummaryRewardItemEasyConditionType = "badge-appearance"
	AttractionrewardsummaryRewardItemEasyConditionType_ACCESSORY_ENCHANT_GEM AttractionrewardsummaryRewardItemEasyConditionType = "accessory-enchant-gem"
	AttractionrewardsummaryRewardItemEasyConditionType_RING_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemEasyConditionType = "ring-enchant-gem-1"
	AttractionrewardsummaryRewardItemEasyConditionType_RING_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemEasyConditionType = "ring-enchant-gem-2"
	AttractionrewardsummaryRewardItemEasyConditionType_RING_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemEasyConditionType = "ring-enchant-gem-3"
	AttractionrewardsummaryRewardItemEasyConditionType_EARRING_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemEasyConditionType = "earring-enchant-gem-1"
	AttractionrewardsummaryRewardItemEasyConditionType_EARRING_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemEasyConditionType = "earring-enchant-gem-2"
	AttractionrewardsummaryRewardItemEasyConditionType_EARRING_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemEasyConditionType = "earring-enchant-gem-3"
	AttractionrewardsummaryRewardItemEasyConditionType_NECKLACE_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemEasyConditionType = "necklace-enchant-gem-1"
	AttractionrewardsummaryRewardItemEasyConditionType_NECKLACE_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemEasyConditionType = "necklace-enchant-gem-2"
	AttractionrewardsummaryRewardItemEasyConditionType_NECKLACE_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemEasyConditionType = "necklace-enchant-gem-3"
	AttractionrewardsummaryRewardItemEasyConditionType_BELT_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemEasyConditionType = "belt-enchant-gem-1"
	AttractionrewardsummaryRewardItemEasyConditionType_BELT_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemEasyConditionType = "belt-enchant-gem-2"
	AttractionrewardsummaryRewardItemEasyConditionType_BELT_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemEasyConditionType = "belt-enchant-gem-3"
	AttractionrewardsummaryRewardItemEasyConditionType_BRACELET_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemEasyConditionType = "bracelet-enchant-gem-1"
	AttractionrewardsummaryRewardItemEasyConditionType_BRACELET_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemEasyConditionType = "bracelet-enchant-gem-2"
	AttractionrewardsummaryRewardItemEasyConditionType_BRACELET_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemEasyConditionType = "bracelet-enchant-gem-3"
	AttractionrewardsummaryRewardItemEasyConditionType_GLOVES_ENCHANT_GEM_1 AttractionrewardsummaryRewardItemEasyConditionType = "gloves-enchant-gem-1"
	AttractionrewardsummaryRewardItemEasyConditionType_GLOVES_ENCHANT_GEM_2 AttractionrewardsummaryRewardItemEasyConditionType = "gloves-enchant-gem-2"
	AttractionrewardsummaryRewardItemEasyConditionType_GLOVES_ENCHANT_GEM_3 AttractionrewardsummaryRewardItemEasyConditionType = "gloves-enchant-gem-3"
	AttractionrewardsummaryRewardItemEasyConditionType_INSTRUMENT AttractionrewardsummaryRewardItemEasyConditionType = "instrument"
	AttractionrewardsummaryRewardItemEasyConditionType_ARMLET_1 AttractionrewardsummaryRewardItemEasyConditionType = "armlet-1"
	AttractionrewardsummaryRewardItemEasyConditionType_ARMLET_2 AttractionrewardsummaryRewardItemEasyConditionType = "armlet-2"
)

func (t *AttractionrewardsummaryRewardItemEasyConditionType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryRewardItemEasyConditionType(string(text))
	return nil
}


// AttractionrewardsummaryAdditionalRewardItemCategory 枚举类型定义
type AttractionrewardsummaryAdditionalRewardItemCategory string

const (
	AttractionrewardsummaryAdditionalRewardItemCategory_NONE AttractionrewardsummaryAdditionalRewardItemCategory = "none"
	AttractionrewardsummaryAdditionalRewardItemCategory_COSTUME AttractionrewardsummaryAdditionalRewardItemCategory = "costume"
	AttractionrewardsummaryAdditionalRewardItemCategory_WEAPON AttractionrewardsummaryAdditionalRewardItemCategory = "weapon"
	AttractionrewardsummaryAdditionalRewardItemCategory_EQUIP_GEM AttractionrewardsummaryAdditionalRewardItemCategory = "equip-gem"
	AttractionrewardsummaryAdditionalRewardItemCategory_ACCESSORY AttractionrewardsummaryAdditionalRewardItemCategory = "accessory"
	AttractionrewardsummaryAdditionalRewardItemCategory_ETC AttractionrewardsummaryAdditionalRewardItemCategory = "etc"
)

func (t *AttractionrewardsummaryAdditionalRewardItemCategory) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryAdditionalRewardItemCategory(string(text))
	return nil
}


// AttractionrewardsummaryAdditionalRewardItemConditionType 枚举类型定义
type AttractionrewardsummaryAdditionalRewardItemConditionType string

const (
	AttractionrewardsummaryAdditionalRewardItemConditionType_NONE AttractionrewardsummaryAdditionalRewardItemConditionType = "none"
	AttractionrewardsummaryAdditionalRewardItemConditionType_ALL AttractionrewardsummaryAdditionalRewardItemConditionType = "all"
	AttractionrewardsummaryAdditionalRewardItemConditionType_WEAPON AttractionrewardsummaryAdditionalRewardItemConditionType = "weapon"
	AttractionrewardsummaryAdditionalRewardItemConditionType_SWORD AttractionrewardsummaryAdditionalRewardItemConditionType = "sword"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BLADE_MASTER_SWORD AttractionrewardsummaryAdditionalRewardItemConditionType = "blade-master-sword"
	AttractionrewardsummaryAdditionalRewardItemConditionType_LYN_SWORD AttractionrewardsummaryAdditionalRewardItemConditionType = "lyn-sword"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GAUNTLET AttractionrewardsummaryAdditionalRewardItemConditionType = "gauntlet"
	AttractionrewardsummaryAdditionalRewardItemConditionType_STAFF AttractionrewardsummaryAdditionalRewardItemConditionType = "staff"
	AttractionrewardsummaryAdditionalRewardItemConditionType_AURA_BANGLE AttractionrewardsummaryAdditionalRewardItemConditionType = "aura-bangle"
	AttractionrewardsummaryAdditionalRewardItemConditionType_DAGGER AttractionrewardsummaryAdditionalRewardItemConditionType = "dagger"
	AttractionrewardsummaryAdditionalRewardItemConditionType_AXE AttractionrewardsummaryAdditionalRewardItemConditionType = "axe"
	AttractionrewardsummaryAdditionalRewardItemConditionType_ACCESSORY AttractionrewardsummaryAdditionalRewardItemConditionType = "accessory"
	AttractionrewardsummaryAdditionalRewardItemConditionType_RING AttractionrewardsummaryAdditionalRewardItemConditionType = "ring"
	AttractionrewardsummaryAdditionalRewardItemConditionType_EARRING AttractionrewardsummaryAdditionalRewardItemConditionType = "earring"
	AttractionrewardsummaryAdditionalRewardItemConditionType_NECKLACE AttractionrewardsummaryAdditionalRewardItemConditionType = "necklace"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BELT AttractionrewardsummaryAdditionalRewardItemConditionType = "belt"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BRACELET AttractionrewardsummaryAdditionalRewardItemConditionType = "bracelet"
	AttractionrewardsummaryAdditionalRewardItemConditionType_SOUL AttractionrewardsummaryAdditionalRewardItemConditionType = "soul"
	AttractionrewardsummaryAdditionalRewardItemConditionType_ASSASSIN_DAGGER AttractionrewardsummaryAdditionalRewardItemConditionType = "assassin-dagger"
	AttractionrewardsummaryAdditionalRewardItemConditionType_WARLOCK_DAGGER AttractionrewardsummaryAdditionalRewardItemConditionType = "warlock-dagger"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GEM_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "gem-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GEM_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "gem-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GEM_3 AttractionrewardsummaryAdditionalRewardItemConditionType = "gem-3"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GEM_4 AttractionrewardsummaryAdditionalRewardItemConditionType = "gem-4"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GEM_5 AttractionrewardsummaryAdditionalRewardItemConditionType = "gem-5"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GEM_6 AttractionrewardsummaryAdditionalRewardItemConditionType = "gem-6"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GEM_7 AttractionrewardsummaryAdditionalRewardItemConditionType = "gem-7"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GEM_8 AttractionrewardsummaryAdditionalRewardItemConditionType = "gem-8"
	AttractionrewardsummaryAdditionalRewardItemConditionType_SOUL_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "soul-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GLOVES AttractionrewardsummaryAdditionalRewardItemConditionType = "gloves"
	AttractionrewardsummaryAdditionalRewardItemConditionType_PET_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "pet-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_PET_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "pet-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_KUNG_FU_FIGHTER_GAUNTLET AttractionrewardsummaryAdditionalRewardItemConditionType = "kung-fu-fighter-gauntlet"
	AttractionrewardsummaryAdditionalRewardItemConditionType_SOUL_FIGHTER_GAUNTLET AttractionrewardsummaryAdditionalRewardItemConditionType = "soul-fighter-gauntlet"
	AttractionrewardsummaryAdditionalRewardItemConditionType_SHOOTER_GUN AttractionrewardsummaryAdditionalRewardItemConditionType = "shooter-gun"
	AttractionrewardsummaryAdditionalRewardItemConditionType_RUNE_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "rune-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_RUNE_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "rune-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_WEAPON_ENCHANT_GEM AttractionrewardsummaryAdditionalRewardItemConditionType = "weapon-enchant-gem"
	AttractionrewardsummaryAdditionalRewardItemConditionType_WEAPON_ENCHANT_GEM_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "weapon-enchant-gem-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_WEAPON_ENCHANT_GEM_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "weapon-enchant-gem-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GREAT_SWORD AttractionrewardsummaryAdditionalRewardItemConditionType = "great-sword"
	AttractionrewardsummaryAdditionalRewardItemConditionType_LONG_BOW AttractionrewardsummaryAdditionalRewardItemConditionType = "long-bow"
	AttractionrewardsummaryAdditionalRewardItemConditionType_SPEAR AttractionrewardsummaryAdditionalRewardItemConditionType = "spear"
	AttractionrewardsummaryAdditionalRewardItemConditionType_ORB AttractionrewardsummaryAdditionalRewardItemConditionType = "orb"
	AttractionrewardsummaryAdditionalRewardItemConditionType_DUAL_BLADE AttractionrewardsummaryAdditionalRewardItemConditionType = "dual-blade"
	AttractionrewardsummaryAdditionalRewardItemConditionType_NOVA AttractionrewardsummaryAdditionalRewardItemConditionType = "nova"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BADGE_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "badge-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BADGE_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "badge-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BADGE_3 AttractionrewardsummaryAdditionalRewardItemConditionType = "badge-3"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BADGE_APPEARANCE AttractionrewardsummaryAdditionalRewardItemConditionType = "badge-appearance"
	AttractionrewardsummaryAdditionalRewardItemConditionType_ACCESSORY_ENCHANT_GEM AttractionrewardsummaryAdditionalRewardItemConditionType = "accessory-enchant-gem"
	AttractionrewardsummaryAdditionalRewardItemConditionType_RING_ENCHANT_GEM_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "ring-enchant-gem-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_RING_ENCHANT_GEM_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "ring-enchant-gem-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_RING_ENCHANT_GEM_3 AttractionrewardsummaryAdditionalRewardItemConditionType = "ring-enchant-gem-3"
	AttractionrewardsummaryAdditionalRewardItemConditionType_EARRING_ENCHANT_GEM_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "earring-enchant-gem-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_EARRING_ENCHANT_GEM_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "earring-enchant-gem-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_EARRING_ENCHANT_GEM_3 AttractionrewardsummaryAdditionalRewardItemConditionType = "earring-enchant-gem-3"
	AttractionrewardsummaryAdditionalRewardItemConditionType_NECKLACE_ENCHANT_GEM_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "necklace-enchant-gem-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_NECKLACE_ENCHANT_GEM_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "necklace-enchant-gem-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_NECKLACE_ENCHANT_GEM_3 AttractionrewardsummaryAdditionalRewardItemConditionType = "necklace-enchant-gem-3"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BELT_ENCHANT_GEM_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "belt-enchant-gem-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BELT_ENCHANT_GEM_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "belt-enchant-gem-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BELT_ENCHANT_GEM_3 AttractionrewardsummaryAdditionalRewardItemConditionType = "belt-enchant-gem-3"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BRACELET_ENCHANT_GEM_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "bracelet-enchant-gem-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BRACELET_ENCHANT_GEM_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "bracelet-enchant-gem-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_BRACELET_ENCHANT_GEM_3 AttractionrewardsummaryAdditionalRewardItemConditionType = "bracelet-enchant-gem-3"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GLOVES_ENCHANT_GEM_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "gloves-enchant-gem-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GLOVES_ENCHANT_GEM_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "gloves-enchant-gem-2"
	AttractionrewardsummaryAdditionalRewardItemConditionType_GLOVES_ENCHANT_GEM_3 AttractionrewardsummaryAdditionalRewardItemConditionType = "gloves-enchant-gem-3"
	AttractionrewardsummaryAdditionalRewardItemConditionType_INSTRUMENT AttractionrewardsummaryAdditionalRewardItemConditionType = "instrument"
	AttractionrewardsummaryAdditionalRewardItemConditionType_ARMLET_1 AttractionrewardsummaryAdditionalRewardItemConditionType = "armlet-1"
	AttractionrewardsummaryAdditionalRewardItemConditionType_ARMLET_2 AttractionrewardsummaryAdditionalRewardItemConditionType = "armlet-2"
)

func (t *AttractionrewardsummaryAdditionalRewardItemConditionType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryAdditionalRewardItemConditionType(string(text))
	return nil
}


// AttractionrewardsummaryBonusRewardItemCommonCategory 枚举类型定义
type AttractionrewardsummaryBonusRewardItemCommonCategory string

const (
	AttractionrewardsummaryBonusRewardItemCommonCategory_NONE AttractionrewardsummaryBonusRewardItemCommonCategory = "none"
	AttractionrewardsummaryBonusRewardItemCommonCategory_COSTUME AttractionrewardsummaryBonusRewardItemCommonCategory = "costume"
	AttractionrewardsummaryBonusRewardItemCommonCategory_WEAPON AttractionrewardsummaryBonusRewardItemCommonCategory = "weapon"
	AttractionrewardsummaryBonusRewardItemCommonCategory_EQUIP_GEM AttractionrewardsummaryBonusRewardItemCommonCategory = "equip-gem"
	AttractionrewardsummaryBonusRewardItemCommonCategory_ACCESSORY AttractionrewardsummaryBonusRewardItemCommonCategory = "accessory"
	AttractionrewardsummaryBonusRewardItemCommonCategory_ETC AttractionrewardsummaryBonusRewardItemCommonCategory = "etc"
)

func (t *AttractionrewardsummaryBonusRewardItemCommonCategory) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryBonusRewardItemCommonCategory(string(text))
	return nil
}


// AttractionrewardsummaryBonusRewardItemCommonConditionType 枚举类型定义
type AttractionrewardsummaryBonusRewardItemCommonConditionType string

const (
	AttractionrewardsummaryBonusRewardItemCommonConditionType_NONE AttractionrewardsummaryBonusRewardItemCommonConditionType = "none"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_ALL AttractionrewardsummaryBonusRewardItemCommonConditionType = "all"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_WEAPON AttractionrewardsummaryBonusRewardItemCommonConditionType = "weapon"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_SWORD AttractionrewardsummaryBonusRewardItemCommonConditionType = "sword"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BLADE_MASTER_SWORD AttractionrewardsummaryBonusRewardItemCommonConditionType = "blade-master-sword"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_LYN_SWORD AttractionrewardsummaryBonusRewardItemCommonConditionType = "lyn-sword"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GAUNTLET AttractionrewardsummaryBonusRewardItemCommonConditionType = "gauntlet"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_STAFF AttractionrewardsummaryBonusRewardItemCommonConditionType = "staff"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_AURA_BANGLE AttractionrewardsummaryBonusRewardItemCommonConditionType = "aura-bangle"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_DAGGER AttractionrewardsummaryBonusRewardItemCommonConditionType = "dagger"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_AXE AttractionrewardsummaryBonusRewardItemCommonConditionType = "axe"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_ACCESSORY AttractionrewardsummaryBonusRewardItemCommonConditionType = "accessory"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_RING AttractionrewardsummaryBonusRewardItemCommonConditionType = "ring"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_EARRING AttractionrewardsummaryBonusRewardItemCommonConditionType = "earring"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_NECKLACE AttractionrewardsummaryBonusRewardItemCommonConditionType = "necklace"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BELT AttractionrewardsummaryBonusRewardItemCommonConditionType = "belt"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BRACELET AttractionrewardsummaryBonusRewardItemCommonConditionType = "bracelet"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_SOUL AttractionrewardsummaryBonusRewardItemCommonConditionType = "soul"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_ASSASSIN_DAGGER AttractionrewardsummaryBonusRewardItemCommonConditionType = "assassin-dagger"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_WARLOCK_DAGGER AttractionrewardsummaryBonusRewardItemCommonConditionType = "warlock-dagger"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GEM_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gem-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GEM_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gem-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GEM_3 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gem-3"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GEM_4 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gem-4"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GEM_5 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gem-5"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GEM_6 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gem-6"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GEM_7 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gem-7"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GEM_8 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gem-8"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_SOUL_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "soul-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GLOVES AttractionrewardsummaryBonusRewardItemCommonConditionType = "gloves"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_PET_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "pet-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_PET_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "pet-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_KUNG_FU_FIGHTER_GAUNTLET AttractionrewardsummaryBonusRewardItemCommonConditionType = "kung-fu-fighter-gauntlet"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_SOUL_FIGHTER_GAUNTLET AttractionrewardsummaryBonusRewardItemCommonConditionType = "soul-fighter-gauntlet"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_SHOOTER_GUN AttractionrewardsummaryBonusRewardItemCommonConditionType = "shooter-gun"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_RUNE_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "rune-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_RUNE_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "rune-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_WEAPON_ENCHANT_GEM AttractionrewardsummaryBonusRewardItemCommonConditionType = "weapon-enchant-gem"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_WEAPON_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "weapon-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_WEAPON_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "weapon-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GREAT_SWORD AttractionrewardsummaryBonusRewardItemCommonConditionType = "great-sword"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_LONG_BOW AttractionrewardsummaryBonusRewardItemCommonConditionType = "long-bow"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_SPEAR AttractionrewardsummaryBonusRewardItemCommonConditionType = "spear"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_ORB AttractionrewardsummaryBonusRewardItemCommonConditionType = "orb"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_DUAL_BLADE AttractionrewardsummaryBonusRewardItemCommonConditionType = "dual-blade"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_NOVA AttractionrewardsummaryBonusRewardItemCommonConditionType = "nova"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BADGE_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "badge-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BADGE_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "badge-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BADGE_3 AttractionrewardsummaryBonusRewardItemCommonConditionType = "badge-3"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BADGE_APPEARANCE AttractionrewardsummaryBonusRewardItemCommonConditionType = "badge-appearance"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_ACCESSORY_ENCHANT_GEM AttractionrewardsummaryBonusRewardItemCommonConditionType = "accessory-enchant-gem"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_RING_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "ring-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_RING_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "ring-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_RING_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemCommonConditionType = "ring-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_EARRING_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "earring-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_EARRING_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "earring-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_EARRING_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemCommonConditionType = "earring-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_NECKLACE_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "necklace-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_NECKLACE_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "necklace-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_NECKLACE_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemCommonConditionType = "necklace-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BELT_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "belt-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BELT_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "belt-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BELT_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemCommonConditionType = "belt-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BRACELET_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "bracelet-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BRACELET_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "bracelet-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_BRACELET_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemCommonConditionType = "bracelet-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GLOVES_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gloves-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GLOVES_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gloves-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_GLOVES_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemCommonConditionType = "gloves-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_INSTRUMENT AttractionrewardsummaryBonusRewardItemCommonConditionType = "instrument"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_ARMLET_1 AttractionrewardsummaryBonusRewardItemCommonConditionType = "armlet-1"
	AttractionrewardsummaryBonusRewardItemCommonConditionType_ARMLET_2 AttractionrewardsummaryBonusRewardItemCommonConditionType = "armlet-2"
)

func (t *AttractionrewardsummaryBonusRewardItemCommonConditionType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryBonusRewardItemCommonConditionType(string(text))
	return nil
}


// AttractionrewardsummaryBonusRewardItemEasyCategory 枚举类型定义
type AttractionrewardsummaryBonusRewardItemEasyCategory string

const (
	AttractionrewardsummaryBonusRewardItemEasyCategory_NONE AttractionrewardsummaryBonusRewardItemEasyCategory = "none"
	AttractionrewardsummaryBonusRewardItemEasyCategory_COSTUME AttractionrewardsummaryBonusRewardItemEasyCategory = "costume"
	AttractionrewardsummaryBonusRewardItemEasyCategory_WEAPON AttractionrewardsummaryBonusRewardItemEasyCategory = "weapon"
	AttractionrewardsummaryBonusRewardItemEasyCategory_EQUIP_GEM AttractionrewardsummaryBonusRewardItemEasyCategory = "equip-gem"
	AttractionrewardsummaryBonusRewardItemEasyCategory_ACCESSORY AttractionrewardsummaryBonusRewardItemEasyCategory = "accessory"
	AttractionrewardsummaryBonusRewardItemEasyCategory_ETC AttractionrewardsummaryBonusRewardItemEasyCategory = "etc"
)

func (t *AttractionrewardsummaryBonusRewardItemEasyCategory) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryBonusRewardItemEasyCategory(string(text))
	return nil
}


// AttractionrewardsummaryBonusRewardItemEasyConditionType 枚举类型定义
type AttractionrewardsummaryBonusRewardItemEasyConditionType string

const (
	AttractionrewardsummaryBonusRewardItemEasyConditionType_NONE AttractionrewardsummaryBonusRewardItemEasyConditionType = "none"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_ALL AttractionrewardsummaryBonusRewardItemEasyConditionType = "all"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_WEAPON AttractionrewardsummaryBonusRewardItemEasyConditionType = "weapon"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_SWORD AttractionrewardsummaryBonusRewardItemEasyConditionType = "sword"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BLADE_MASTER_SWORD AttractionrewardsummaryBonusRewardItemEasyConditionType = "blade-master-sword"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_LYN_SWORD AttractionrewardsummaryBonusRewardItemEasyConditionType = "lyn-sword"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GAUNTLET AttractionrewardsummaryBonusRewardItemEasyConditionType = "gauntlet"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_STAFF AttractionrewardsummaryBonusRewardItemEasyConditionType = "staff"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_AURA_BANGLE AttractionrewardsummaryBonusRewardItemEasyConditionType = "aura-bangle"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_DAGGER AttractionrewardsummaryBonusRewardItemEasyConditionType = "dagger"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_AXE AttractionrewardsummaryBonusRewardItemEasyConditionType = "axe"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_ACCESSORY AttractionrewardsummaryBonusRewardItemEasyConditionType = "accessory"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_RING AttractionrewardsummaryBonusRewardItemEasyConditionType = "ring"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_EARRING AttractionrewardsummaryBonusRewardItemEasyConditionType = "earring"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_NECKLACE AttractionrewardsummaryBonusRewardItemEasyConditionType = "necklace"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BELT AttractionrewardsummaryBonusRewardItemEasyConditionType = "belt"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BRACELET AttractionrewardsummaryBonusRewardItemEasyConditionType = "bracelet"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_SOUL AttractionrewardsummaryBonusRewardItemEasyConditionType = "soul"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_ASSASSIN_DAGGER AttractionrewardsummaryBonusRewardItemEasyConditionType = "assassin-dagger"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_WARLOCK_DAGGER AttractionrewardsummaryBonusRewardItemEasyConditionType = "warlock-dagger"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GEM_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gem-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GEM_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gem-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GEM_3 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gem-3"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GEM_4 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gem-4"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GEM_5 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gem-5"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GEM_6 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gem-6"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GEM_7 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gem-7"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GEM_8 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gem-8"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_SOUL_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "soul-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GLOVES AttractionrewardsummaryBonusRewardItemEasyConditionType = "gloves"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_PET_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "pet-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_PET_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "pet-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_KUNG_FU_FIGHTER_GAUNTLET AttractionrewardsummaryBonusRewardItemEasyConditionType = "kung-fu-fighter-gauntlet"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_SOUL_FIGHTER_GAUNTLET AttractionrewardsummaryBonusRewardItemEasyConditionType = "soul-fighter-gauntlet"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_SHOOTER_GUN AttractionrewardsummaryBonusRewardItemEasyConditionType = "shooter-gun"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_RUNE_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "rune-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_RUNE_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "rune-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_WEAPON_ENCHANT_GEM AttractionrewardsummaryBonusRewardItemEasyConditionType = "weapon-enchant-gem"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_WEAPON_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "weapon-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_WEAPON_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "weapon-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GREAT_SWORD AttractionrewardsummaryBonusRewardItemEasyConditionType = "great-sword"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_LONG_BOW AttractionrewardsummaryBonusRewardItemEasyConditionType = "long-bow"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_SPEAR AttractionrewardsummaryBonusRewardItemEasyConditionType = "spear"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_ORB AttractionrewardsummaryBonusRewardItemEasyConditionType = "orb"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_DUAL_BLADE AttractionrewardsummaryBonusRewardItemEasyConditionType = "dual-blade"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_NOVA AttractionrewardsummaryBonusRewardItemEasyConditionType = "nova"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BADGE_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "badge-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BADGE_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "badge-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BADGE_3 AttractionrewardsummaryBonusRewardItemEasyConditionType = "badge-3"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BADGE_APPEARANCE AttractionrewardsummaryBonusRewardItemEasyConditionType = "badge-appearance"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_ACCESSORY_ENCHANT_GEM AttractionrewardsummaryBonusRewardItemEasyConditionType = "accessory-enchant-gem"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_RING_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "ring-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_RING_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "ring-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_RING_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemEasyConditionType = "ring-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_EARRING_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "earring-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_EARRING_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "earring-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_EARRING_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemEasyConditionType = "earring-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_NECKLACE_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "necklace-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_NECKLACE_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "necklace-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_NECKLACE_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemEasyConditionType = "necklace-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BELT_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "belt-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BELT_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "belt-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BELT_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemEasyConditionType = "belt-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BRACELET_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "bracelet-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BRACELET_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "bracelet-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_BRACELET_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemEasyConditionType = "bracelet-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GLOVES_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gloves-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GLOVES_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gloves-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_GLOVES_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemEasyConditionType = "gloves-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_INSTRUMENT AttractionrewardsummaryBonusRewardItemEasyConditionType = "instrument"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_ARMLET_1 AttractionrewardsummaryBonusRewardItemEasyConditionType = "armlet-1"
	AttractionrewardsummaryBonusRewardItemEasyConditionType_ARMLET_2 AttractionrewardsummaryBonusRewardItemEasyConditionType = "armlet-2"
)

func (t *AttractionrewardsummaryBonusRewardItemEasyConditionType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryBonusRewardItemEasyConditionType(string(text))
	return nil
}


// AttractionrewardsummaryBonusRewardItemNormalCategory 枚举类型定义
type AttractionrewardsummaryBonusRewardItemNormalCategory string

const (
	AttractionrewardsummaryBonusRewardItemNormalCategory_NONE AttractionrewardsummaryBonusRewardItemNormalCategory = "none"
	AttractionrewardsummaryBonusRewardItemNormalCategory_COSTUME AttractionrewardsummaryBonusRewardItemNormalCategory = "costume"
	AttractionrewardsummaryBonusRewardItemNormalCategory_WEAPON AttractionrewardsummaryBonusRewardItemNormalCategory = "weapon"
	AttractionrewardsummaryBonusRewardItemNormalCategory_EQUIP_GEM AttractionrewardsummaryBonusRewardItemNormalCategory = "equip-gem"
	AttractionrewardsummaryBonusRewardItemNormalCategory_ACCESSORY AttractionrewardsummaryBonusRewardItemNormalCategory = "accessory"
	AttractionrewardsummaryBonusRewardItemNormalCategory_ETC AttractionrewardsummaryBonusRewardItemNormalCategory = "etc"
)

func (t *AttractionrewardsummaryBonusRewardItemNormalCategory) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryBonusRewardItemNormalCategory(string(text))
	return nil
}


// AttractionrewardsummaryBonusRewardItemNormalConditionType 枚举类型定义
type AttractionrewardsummaryBonusRewardItemNormalConditionType string

const (
	AttractionrewardsummaryBonusRewardItemNormalConditionType_NONE AttractionrewardsummaryBonusRewardItemNormalConditionType = "none"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_ALL AttractionrewardsummaryBonusRewardItemNormalConditionType = "all"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_WEAPON AttractionrewardsummaryBonusRewardItemNormalConditionType = "weapon"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_SWORD AttractionrewardsummaryBonusRewardItemNormalConditionType = "sword"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BLADE_MASTER_SWORD AttractionrewardsummaryBonusRewardItemNormalConditionType = "blade-master-sword"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_LYN_SWORD AttractionrewardsummaryBonusRewardItemNormalConditionType = "lyn-sword"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GAUNTLET AttractionrewardsummaryBonusRewardItemNormalConditionType = "gauntlet"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_STAFF AttractionrewardsummaryBonusRewardItemNormalConditionType = "staff"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_AURA_BANGLE AttractionrewardsummaryBonusRewardItemNormalConditionType = "aura-bangle"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_DAGGER AttractionrewardsummaryBonusRewardItemNormalConditionType = "dagger"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_AXE AttractionrewardsummaryBonusRewardItemNormalConditionType = "axe"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_ACCESSORY AttractionrewardsummaryBonusRewardItemNormalConditionType = "accessory"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_RING AttractionrewardsummaryBonusRewardItemNormalConditionType = "ring"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_EARRING AttractionrewardsummaryBonusRewardItemNormalConditionType = "earring"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_NECKLACE AttractionrewardsummaryBonusRewardItemNormalConditionType = "necklace"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BELT AttractionrewardsummaryBonusRewardItemNormalConditionType = "belt"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BRACELET AttractionrewardsummaryBonusRewardItemNormalConditionType = "bracelet"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_SOUL AttractionrewardsummaryBonusRewardItemNormalConditionType = "soul"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_ASSASSIN_DAGGER AttractionrewardsummaryBonusRewardItemNormalConditionType = "assassin-dagger"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_WARLOCK_DAGGER AttractionrewardsummaryBonusRewardItemNormalConditionType = "warlock-dagger"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GEM_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gem-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GEM_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gem-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GEM_3 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gem-3"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GEM_4 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gem-4"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GEM_5 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gem-5"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GEM_6 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gem-6"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GEM_7 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gem-7"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GEM_8 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gem-8"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_SOUL_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "soul-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GLOVES AttractionrewardsummaryBonusRewardItemNormalConditionType = "gloves"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_PET_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "pet-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_PET_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "pet-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_KUNG_FU_FIGHTER_GAUNTLET AttractionrewardsummaryBonusRewardItemNormalConditionType = "kung-fu-fighter-gauntlet"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_SOUL_FIGHTER_GAUNTLET AttractionrewardsummaryBonusRewardItemNormalConditionType = "soul-fighter-gauntlet"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_SHOOTER_GUN AttractionrewardsummaryBonusRewardItemNormalConditionType = "shooter-gun"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_RUNE_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "rune-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_RUNE_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "rune-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_WEAPON_ENCHANT_GEM AttractionrewardsummaryBonusRewardItemNormalConditionType = "weapon-enchant-gem"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_WEAPON_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "weapon-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_WEAPON_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "weapon-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GREAT_SWORD AttractionrewardsummaryBonusRewardItemNormalConditionType = "great-sword"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_LONG_BOW AttractionrewardsummaryBonusRewardItemNormalConditionType = "long-bow"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_SPEAR AttractionrewardsummaryBonusRewardItemNormalConditionType = "spear"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_ORB AttractionrewardsummaryBonusRewardItemNormalConditionType = "orb"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_DUAL_BLADE AttractionrewardsummaryBonusRewardItemNormalConditionType = "dual-blade"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_NOVA AttractionrewardsummaryBonusRewardItemNormalConditionType = "nova"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BADGE_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "badge-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BADGE_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "badge-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BADGE_3 AttractionrewardsummaryBonusRewardItemNormalConditionType = "badge-3"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BADGE_APPEARANCE AttractionrewardsummaryBonusRewardItemNormalConditionType = "badge-appearance"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_ACCESSORY_ENCHANT_GEM AttractionrewardsummaryBonusRewardItemNormalConditionType = "accessory-enchant-gem"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_RING_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "ring-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_RING_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "ring-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_RING_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemNormalConditionType = "ring-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_EARRING_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "earring-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_EARRING_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "earring-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_EARRING_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemNormalConditionType = "earring-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_NECKLACE_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "necklace-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_NECKLACE_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "necklace-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_NECKLACE_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemNormalConditionType = "necklace-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BELT_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "belt-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BELT_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "belt-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BELT_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemNormalConditionType = "belt-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BRACELET_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "bracelet-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BRACELET_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "bracelet-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_BRACELET_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemNormalConditionType = "bracelet-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GLOVES_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gloves-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GLOVES_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gloves-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_GLOVES_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemNormalConditionType = "gloves-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_INSTRUMENT AttractionrewardsummaryBonusRewardItemNormalConditionType = "instrument"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_ARMLET_1 AttractionrewardsummaryBonusRewardItemNormalConditionType = "armlet-1"
	AttractionrewardsummaryBonusRewardItemNormalConditionType_ARMLET_2 AttractionrewardsummaryBonusRewardItemNormalConditionType = "armlet-2"
)

func (t *AttractionrewardsummaryBonusRewardItemNormalConditionType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryBonusRewardItemNormalConditionType(string(text))
	return nil
}


// AttractionrewardsummaryBonusRewardItemHardCategory 枚举类型定义
type AttractionrewardsummaryBonusRewardItemHardCategory string

const (
	AttractionrewardsummaryBonusRewardItemHardCategory_NONE AttractionrewardsummaryBonusRewardItemHardCategory = "none"
	AttractionrewardsummaryBonusRewardItemHardCategory_COSTUME AttractionrewardsummaryBonusRewardItemHardCategory = "costume"
	AttractionrewardsummaryBonusRewardItemHardCategory_WEAPON AttractionrewardsummaryBonusRewardItemHardCategory = "weapon"
	AttractionrewardsummaryBonusRewardItemHardCategory_EQUIP_GEM AttractionrewardsummaryBonusRewardItemHardCategory = "equip-gem"
	AttractionrewardsummaryBonusRewardItemHardCategory_ACCESSORY AttractionrewardsummaryBonusRewardItemHardCategory = "accessory"
	AttractionrewardsummaryBonusRewardItemHardCategory_ETC AttractionrewardsummaryBonusRewardItemHardCategory = "etc"
)

func (t *AttractionrewardsummaryBonusRewardItemHardCategory) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryBonusRewardItemHardCategory(string(text))
	return nil
}


// AttractionrewardsummaryBonusRewardItemHardConditionType 枚举类型定义
type AttractionrewardsummaryBonusRewardItemHardConditionType string

const (
	AttractionrewardsummaryBonusRewardItemHardConditionType_NONE AttractionrewardsummaryBonusRewardItemHardConditionType = "none"
	AttractionrewardsummaryBonusRewardItemHardConditionType_ALL AttractionrewardsummaryBonusRewardItemHardConditionType = "all"
	AttractionrewardsummaryBonusRewardItemHardConditionType_WEAPON AttractionrewardsummaryBonusRewardItemHardConditionType = "weapon"
	AttractionrewardsummaryBonusRewardItemHardConditionType_SWORD AttractionrewardsummaryBonusRewardItemHardConditionType = "sword"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BLADE_MASTER_SWORD AttractionrewardsummaryBonusRewardItemHardConditionType = "blade-master-sword"
	AttractionrewardsummaryBonusRewardItemHardConditionType_LYN_SWORD AttractionrewardsummaryBonusRewardItemHardConditionType = "lyn-sword"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GAUNTLET AttractionrewardsummaryBonusRewardItemHardConditionType = "gauntlet"
	AttractionrewardsummaryBonusRewardItemHardConditionType_STAFF AttractionrewardsummaryBonusRewardItemHardConditionType = "staff"
	AttractionrewardsummaryBonusRewardItemHardConditionType_AURA_BANGLE AttractionrewardsummaryBonusRewardItemHardConditionType = "aura-bangle"
	AttractionrewardsummaryBonusRewardItemHardConditionType_DAGGER AttractionrewardsummaryBonusRewardItemHardConditionType = "dagger"
	AttractionrewardsummaryBonusRewardItemHardConditionType_AXE AttractionrewardsummaryBonusRewardItemHardConditionType = "axe"
	AttractionrewardsummaryBonusRewardItemHardConditionType_ACCESSORY AttractionrewardsummaryBonusRewardItemHardConditionType = "accessory"
	AttractionrewardsummaryBonusRewardItemHardConditionType_RING AttractionrewardsummaryBonusRewardItemHardConditionType = "ring"
	AttractionrewardsummaryBonusRewardItemHardConditionType_EARRING AttractionrewardsummaryBonusRewardItemHardConditionType = "earring"
	AttractionrewardsummaryBonusRewardItemHardConditionType_NECKLACE AttractionrewardsummaryBonusRewardItemHardConditionType = "necklace"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BELT AttractionrewardsummaryBonusRewardItemHardConditionType = "belt"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BRACELET AttractionrewardsummaryBonusRewardItemHardConditionType = "bracelet"
	AttractionrewardsummaryBonusRewardItemHardConditionType_SOUL AttractionrewardsummaryBonusRewardItemHardConditionType = "soul"
	AttractionrewardsummaryBonusRewardItemHardConditionType_ASSASSIN_DAGGER AttractionrewardsummaryBonusRewardItemHardConditionType = "assassin-dagger"
	AttractionrewardsummaryBonusRewardItemHardConditionType_WARLOCK_DAGGER AttractionrewardsummaryBonusRewardItemHardConditionType = "warlock-dagger"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GEM_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "gem-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GEM_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "gem-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GEM_3 AttractionrewardsummaryBonusRewardItemHardConditionType = "gem-3"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GEM_4 AttractionrewardsummaryBonusRewardItemHardConditionType = "gem-4"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GEM_5 AttractionrewardsummaryBonusRewardItemHardConditionType = "gem-5"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GEM_6 AttractionrewardsummaryBonusRewardItemHardConditionType = "gem-6"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GEM_7 AttractionrewardsummaryBonusRewardItemHardConditionType = "gem-7"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GEM_8 AttractionrewardsummaryBonusRewardItemHardConditionType = "gem-8"
	AttractionrewardsummaryBonusRewardItemHardConditionType_SOUL_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "soul-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GLOVES AttractionrewardsummaryBonusRewardItemHardConditionType = "gloves"
	AttractionrewardsummaryBonusRewardItemHardConditionType_PET_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "pet-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_PET_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "pet-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_KUNG_FU_FIGHTER_GAUNTLET AttractionrewardsummaryBonusRewardItemHardConditionType = "kung-fu-fighter-gauntlet"
	AttractionrewardsummaryBonusRewardItemHardConditionType_SOUL_FIGHTER_GAUNTLET AttractionrewardsummaryBonusRewardItemHardConditionType = "soul-fighter-gauntlet"
	AttractionrewardsummaryBonusRewardItemHardConditionType_SHOOTER_GUN AttractionrewardsummaryBonusRewardItemHardConditionType = "shooter-gun"
	AttractionrewardsummaryBonusRewardItemHardConditionType_RUNE_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "rune-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_RUNE_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "rune-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_WEAPON_ENCHANT_GEM AttractionrewardsummaryBonusRewardItemHardConditionType = "weapon-enchant-gem"
	AttractionrewardsummaryBonusRewardItemHardConditionType_WEAPON_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "weapon-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_WEAPON_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "weapon-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GREAT_SWORD AttractionrewardsummaryBonusRewardItemHardConditionType = "great-sword"
	AttractionrewardsummaryBonusRewardItemHardConditionType_LONG_BOW AttractionrewardsummaryBonusRewardItemHardConditionType = "long-bow"
	AttractionrewardsummaryBonusRewardItemHardConditionType_SPEAR AttractionrewardsummaryBonusRewardItemHardConditionType = "spear"
	AttractionrewardsummaryBonusRewardItemHardConditionType_ORB AttractionrewardsummaryBonusRewardItemHardConditionType = "orb"
	AttractionrewardsummaryBonusRewardItemHardConditionType_DUAL_BLADE AttractionrewardsummaryBonusRewardItemHardConditionType = "dual-blade"
	AttractionrewardsummaryBonusRewardItemHardConditionType_NOVA AttractionrewardsummaryBonusRewardItemHardConditionType = "nova"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BADGE_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "badge-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BADGE_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "badge-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BADGE_3 AttractionrewardsummaryBonusRewardItemHardConditionType = "badge-3"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BADGE_APPEARANCE AttractionrewardsummaryBonusRewardItemHardConditionType = "badge-appearance"
	AttractionrewardsummaryBonusRewardItemHardConditionType_ACCESSORY_ENCHANT_GEM AttractionrewardsummaryBonusRewardItemHardConditionType = "accessory-enchant-gem"
	AttractionrewardsummaryBonusRewardItemHardConditionType_RING_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "ring-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_RING_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "ring-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_RING_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemHardConditionType = "ring-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemHardConditionType_EARRING_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "earring-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_EARRING_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "earring-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_EARRING_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemHardConditionType = "earring-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemHardConditionType_NECKLACE_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "necklace-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_NECKLACE_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "necklace-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_NECKLACE_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemHardConditionType = "necklace-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BELT_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "belt-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BELT_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "belt-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BELT_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemHardConditionType = "belt-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BRACELET_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "bracelet-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BRACELET_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "bracelet-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_BRACELET_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemHardConditionType = "bracelet-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GLOVES_ENCHANT_GEM_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "gloves-enchant-gem-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GLOVES_ENCHANT_GEM_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "gloves-enchant-gem-2"
	AttractionrewardsummaryBonusRewardItemHardConditionType_GLOVES_ENCHANT_GEM_3 AttractionrewardsummaryBonusRewardItemHardConditionType = "gloves-enchant-gem-3"
	AttractionrewardsummaryBonusRewardItemHardConditionType_INSTRUMENT AttractionrewardsummaryBonusRewardItemHardConditionType = "instrument"
	AttractionrewardsummaryBonusRewardItemHardConditionType_ARMLET_1 AttractionrewardsummaryBonusRewardItemHardConditionType = "armlet-1"
	AttractionrewardsummaryBonusRewardItemHardConditionType_ARMLET_2 AttractionrewardsummaryBonusRewardItemHardConditionType = "armlet-2"
)

func (t *AttractionrewardsummaryBonusRewardItemHardConditionType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryBonusRewardItemHardConditionType(string(text))
	return nil
}


// AttractionrewardsummaryBonusRewardDifficultyType 枚举类型定义
type AttractionrewardsummaryBonusRewardDifficultyType string

const (
	AttractionrewardsummaryBonusRewardDifficultyType_NONE AttractionrewardsummaryBonusRewardDifficultyType = "none"
	AttractionrewardsummaryBonusRewardDifficultyType_EASY AttractionrewardsummaryBonusRewardDifficultyType = "easy"
	AttractionrewardsummaryBonusRewardDifficultyType_NORMAL AttractionrewardsummaryBonusRewardDifficultyType = "normal"
	AttractionrewardsummaryBonusRewardDifficultyType_HARD AttractionrewardsummaryBonusRewardDifficultyType = "hard"
)

func (t *AttractionrewardsummaryBonusRewardDifficultyType) UnmarshalText(text []byte) error {
	*t = AttractionrewardsummaryBonusRewardDifficultyType(string(text))
	return nil
}

