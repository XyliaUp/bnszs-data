package game

import (
	"bnszs-data/models"
)

// GuildCraftRecipe 模型
type GuildCraftRecipe struct {
	models.Record
	Id                             int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias                          string `bns:"alias;required:true;max:50" json:"alias" xml:"alias,attr"`
	CraftType                      GuildCraftRecipeCraftType `bns:"craft-type;required:true;max:0" json:"craft-type" xml:"craft-type,attr"`
	RequiredGuildLevel             int8 `bns:"required-guild-level;required:true;min:-128;max:127" json:"required-guild-level" xml:"required-guild-level,attr"`
	RequiredFaction                string `bns:"required-faction;max:0" json:"required-faction" xml:"required-faction,attr"`
	ProductionType                 GuildCraftRecipeProductionType `bns:"production-type;repeat:7;max:0;default:none" json:"production-type" xml:"production-type,attr"`
	ProductionTypeRequiredExp      []int16 `bns:"production-type-required-exp;repeat:7;max:32767;default:0" json:"production-type-required-exp" xml:"production-type-required-exp,attr"`
	ProductionTypeRequiredPcCount  []int8 `bns:"production-type-required-pc-count;repeat:7;max:127;default:0" json:"production-type-required-pc-count" xml:"production-type-required-pc-count,attr"`
	ContractMoney                  int32 `bns:"contract-money;default:0" json:"contract-money" xml:"contract-money,attr"`
	ContractItem                   []string `bns:"contract-item;repeat:5;max:0" json:"contract-item" xml:"contract-item,attr"`
	ContractItemCount              []int16 `bns:"contract-item-count;repeat:5;min:-32768;max:32767;default:0" json:"contract-item-count" xml:"contract-item-count,attr"`
	ContractBmItem                 string `bns:"contract-bm-item;max:0" json:"contract-bm-item" xml:"contract-bm-item,attr"`
	ContractBmItemCount            int16 `bns:"contract-bm-item-count;max:32767;default:0" json:"contract-bm-item-count" xml:"contract-bm-item-count,attr"`
	RentBmItem                     string `bns:"rent-bm-item;max:0" json:"rent-bm-item" xml:"rent-bm-item,attr"`
	RentBmItemCount                int16 `bns:"rent-bm-item-count;max:32767;default:0" json:"rent-bm-item-count" xml:"rent-bm-item-count,attr"`
	Material                       []string `bns:"material;repeat:15;max:0" json:"material" xml:"material,attr"`
	MaterialCount                  []int16 `bns:"material-count;repeat:15;max:32767;default:0" json:"material-count" xml:"material-count,attr"`
	MaterialDonationPoint          []int16 `bns:"material-donation-point;repeat:15;max:32767;default:0" json:"material-donation-point" xml:"material-donation-point,attr"`
	BrandMaterial                  []string `bns:"brand-material;repeat:3;max:0" json:"brand-material" xml:"brand-material,attr"`
	BrandMaterialConditionType     GuildCraftRecipeBrandMaterialConditionType `bns:"brand-material-condition-type;repeat:3;max:0;default:all" json:"brand-material-condition-type" xml:"brand-material-condition-type,attr"`
	BrandMaterialCount             []int16 `bns:"brand-material-count;repeat:3;max:32767;default:0" json:"brand-material-count" xml:"brand-material-count,attr"`
	BrandMaterialDonationPoint     []int16 `bns:"brand-material-donation-point;repeat:3;max:32767;default:0" json:"brand-material-donation-point" xml:"brand-material-donation-point,attr"`
	TimeCost                       int32 `bns:"time-cost;required:true;min:-2147483647" json:"time-cost" xml:"time-cost,attr"`
	Result                         string `bns:"result;max:0" json:"result" xml:"result,attr"`
	ResultCount                    int16 `bns:"result-count;max:32767;default:0" json:"result-count" xml:"result-count,attr"`
	ResultBonusGuildlevel          int8 `bns:"result-bonus-guildlevel;min:-128;max:127;default:0" json:"result-bonus-guildlevel" xml:"result-bonus-guildlevel,attr"`
	ResultBonusCount               int16 `bns:"result-bonus-count;min:-32768;max:32767;default:0" json:"result-bonus-count" xml:"result-bonus-count,attr"`
	ResultReceiveType              GuildCraftRecipeResultReceiveType `bns:"result-receive-type;max:0;default:authorized" json:"result-receive-type" xml:"result-receive-type,attr"`
	UseState                       GuildCraftRecipeUseState `bns:"use-state;max:0;default:in-use" json:"use-state" xml:"use-state,attr"`
}

// 指定表名
func (GuildCraftRecipe) TableName() string {
	return "GuildCraftRecipeData.xml"
}

// 指定版本
func (GuildCraftRecipe) TableVersion() string {
	return "0.3"
}


// GuildCraftRecipeCraftType 枚举类型定义
type GuildCraftRecipeCraftType string

const (
	GuildCraftRecipeCraftType_NONE GuildCraftRecipeCraftType = "none"
	GuildCraftRecipeCraftType_SMALL GuildCraftRecipeCraftType = "small"
	GuildCraftRecipeCraftType_BIG GuildCraftRecipeCraftType = "big"
)

func (t *GuildCraftRecipeCraftType) UnmarshalText(text []byte) error {
	*t = GuildCraftRecipeCraftType(string(text))
	return nil
}


// GuildCraftRecipeProductionType 枚举类型定义
type GuildCraftRecipeProductionType string

const (
	GuildCraftRecipeProductionType_NONE GuildCraftRecipeProductionType = "none"
	GuildCraftRecipeProductionType_PRODUCTION_TYPE_1 GuildCraftRecipeProductionType = "production-type-1"
	GuildCraftRecipeProductionType_PRODUCTION_TYPE_2 GuildCraftRecipeProductionType = "production-type-2"
	GuildCraftRecipeProductionType_PRODUCTION_TYPE_3 GuildCraftRecipeProductionType = "production-type-3"
	GuildCraftRecipeProductionType_PRODUCTION_TYPE_4 GuildCraftRecipeProductionType = "production-type-4"
	GuildCraftRecipeProductionType_PRODUCTION_TYPE_5 GuildCraftRecipeProductionType = "production-type-5"
	GuildCraftRecipeProductionType_PRODUCTION_TYPE_6 GuildCraftRecipeProductionType = "production-type-6"
	GuildCraftRecipeProductionType_PRODUCTION_TYPE_7 GuildCraftRecipeProductionType = "production-type-7"
	GuildCraftRecipeProductionType_GATHERING_TYPE_1 GuildCraftRecipeProductionType = "gathering-type-1"
	GuildCraftRecipeProductionType_GATHERING_TYPE_2 GuildCraftRecipeProductionType = "gathering-type-2"
	GuildCraftRecipeProductionType_GATHERING_TYPE_3 GuildCraftRecipeProductionType = "gathering-type-3"
	GuildCraftRecipeProductionType_GATHERING_TYPE_4 GuildCraftRecipeProductionType = "gathering-type-4"
	GuildCraftRecipeProductionType_GATHERING_TYPE_5 GuildCraftRecipeProductionType = "gathering-type-5"
	GuildCraftRecipeProductionType_GATHERING_TYPE_6 GuildCraftRecipeProductionType = "gathering-type-6"
	GuildCraftRecipeProductionType_GATHERING_TYPE_7 GuildCraftRecipeProductionType = "gathering-type-7"
)

func (t *GuildCraftRecipeProductionType) UnmarshalText(text []byte) error {
	*t = GuildCraftRecipeProductionType(string(text))
	return nil
}


// GuildCraftRecipeBrandMaterialConditionType 枚举类型定义
type GuildCraftRecipeBrandMaterialConditionType string

const (
	GuildCraftRecipeBrandMaterialConditionType_NONE GuildCraftRecipeBrandMaterialConditionType = "none"
	GuildCraftRecipeBrandMaterialConditionType_ALL GuildCraftRecipeBrandMaterialConditionType = "all"
	GuildCraftRecipeBrandMaterialConditionType_WEAPON GuildCraftRecipeBrandMaterialConditionType = "weapon"
	GuildCraftRecipeBrandMaterialConditionType_SWORD GuildCraftRecipeBrandMaterialConditionType = "sword"
	GuildCraftRecipeBrandMaterialConditionType_BLADE_MASTER_SWORD GuildCraftRecipeBrandMaterialConditionType = "blade-master-sword"
	GuildCraftRecipeBrandMaterialConditionType_LYN_SWORD GuildCraftRecipeBrandMaterialConditionType = "lyn-sword"
	GuildCraftRecipeBrandMaterialConditionType_GAUNTLET GuildCraftRecipeBrandMaterialConditionType = "gauntlet"
	GuildCraftRecipeBrandMaterialConditionType_STAFF GuildCraftRecipeBrandMaterialConditionType = "staff"
	GuildCraftRecipeBrandMaterialConditionType_AURA_BANGLE GuildCraftRecipeBrandMaterialConditionType = "aura-bangle"
	GuildCraftRecipeBrandMaterialConditionType_DAGGER GuildCraftRecipeBrandMaterialConditionType = "dagger"
	GuildCraftRecipeBrandMaterialConditionType_AXE GuildCraftRecipeBrandMaterialConditionType = "axe"
	GuildCraftRecipeBrandMaterialConditionType_ACCESSORY GuildCraftRecipeBrandMaterialConditionType = "accessory"
	GuildCraftRecipeBrandMaterialConditionType_RING GuildCraftRecipeBrandMaterialConditionType = "ring"
	GuildCraftRecipeBrandMaterialConditionType_EARRING GuildCraftRecipeBrandMaterialConditionType = "earring"
	GuildCraftRecipeBrandMaterialConditionType_NECKLACE GuildCraftRecipeBrandMaterialConditionType = "necklace"
	GuildCraftRecipeBrandMaterialConditionType_BELT GuildCraftRecipeBrandMaterialConditionType = "belt"
	GuildCraftRecipeBrandMaterialConditionType_BRACELET GuildCraftRecipeBrandMaterialConditionType = "bracelet"
	GuildCraftRecipeBrandMaterialConditionType_SOUL GuildCraftRecipeBrandMaterialConditionType = "soul"
	GuildCraftRecipeBrandMaterialConditionType_ASSASSIN_DAGGER GuildCraftRecipeBrandMaterialConditionType = "assassin-dagger"
	GuildCraftRecipeBrandMaterialConditionType_WARLOCK_DAGGER GuildCraftRecipeBrandMaterialConditionType = "warlock-dagger"
	GuildCraftRecipeBrandMaterialConditionType_GEM_1 GuildCraftRecipeBrandMaterialConditionType = "gem-1"
	GuildCraftRecipeBrandMaterialConditionType_GEM_2 GuildCraftRecipeBrandMaterialConditionType = "gem-2"
	GuildCraftRecipeBrandMaterialConditionType_GEM_3 GuildCraftRecipeBrandMaterialConditionType = "gem-3"
	GuildCraftRecipeBrandMaterialConditionType_GEM_4 GuildCraftRecipeBrandMaterialConditionType = "gem-4"
	GuildCraftRecipeBrandMaterialConditionType_GEM_5 GuildCraftRecipeBrandMaterialConditionType = "gem-5"
	GuildCraftRecipeBrandMaterialConditionType_GEM_6 GuildCraftRecipeBrandMaterialConditionType = "gem-6"
	GuildCraftRecipeBrandMaterialConditionType_GEM_7 GuildCraftRecipeBrandMaterialConditionType = "gem-7"
	GuildCraftRecipeBrandMaterialConditionType_GEM_8 GuildCraftRecipeBrandMaterialConditionType = "gem-8"
	GuildCraftRecipeBrandMaterialConditionType_SOUL_2 GuildCraftRecipeBrandMaterialConditionType = "soul-2"
	GuildCraftRecipeBrandMaterialConditionType_GLOVES GuildCraftRecipeBrandMaterialConditionType = "gloves"
	GuildCraftRecipeBrandMaterialConditionType_PET_1 GuildCraftRecipeBrandMaterialConditionType = "pet-1"
	GuildCraftRecipeBrandMaterialConditionType_PET_2 GuildCraftRecipeBrandMaterialConditionType = "pet-2"
	GuildCraftRecipeBrandMaterialConditionType_KUNG_FU_FIGHTER_GAUNTLET GuildCraftRecipeBrandMaterialConditionType = "kung-fu-fighter-gauntlet"
	GuildCraftRecipeBrandMaterialConditionType_SOUL_FIGHTER_GAUNTLET GuildCraftRecipeBrandMaterialConditionType = "soul-fighter-gauntlet"
	GuildCraftRecipeBrandMaterialConditionType_SHOOTER_GUN GuildCraftRecipeBrandMaterialConditionType = "shooter-gun"
	GuildCraftRecipeBrandMaterialConditionType_RUNE_1 GuildCraftRecipeBrandMaterialConditionType = "rune-1"
	GuildCraftRecipeBrandMaterialConditionType_RUNE_2 GuildCraftRecipeBrandMaterialConditionType = "rune-2"
	GuildCraftRecipeBrandMaterialConditionType_WEAPON_ENCHANT_GEM GuildCraftRecipeBrandMaterialConditionType = "weapon-enchant-gem"
	GuildCraftRecipeBrandMaterialConditionType_WEAPON_ENCHANT_GEM_1 GuildCraftRecipeBrandMaterialConditionType = "weapon-enchant-gem-1"
	GuildCraftRecipeBrandMaterialConditionType_WEAPON_ENCHANT_GEM_2 GuildCraftRecipeBrandMaterialConditionType = "weapon-enchant-gem-2"
	GuildCraftRecipeBrandMaterialConditionType_GREAT_SWORD GuildCraftRecipeBrandMaterialConditionType = "great-sword"
	GuildCraftRecipeBrandMaterialConditionType_LONG_BOW GuildCraftRecipeBrandMaterialConditionType = "long-bow"
	GuildCraftRecipeBrandMaterialConditionType_SPEAR GuildCraftRecipeBrandMaterialConditionType = "spear"
	GuildCraftRecipeBrandMaterialConditionType_ORB GuildCraftRecipeBrandMaterialConditionType = "orb"
	GuildCraftRecipeBrandMaterialConditionType_DUAL_BLADE GuildCraftRecipeBrandMaterialConditionType = "dual-blade"
	GuildCraftRecipeBrandMaterialConditionType_NOVA GuildCraftRecipeBrandMaterialConditionType = "nova"
	GuildCraftRecipeBrandMaterialConditionType_BADGE_1 GuildCraftRecipeBrandMaterialConditionType = "badge-1"
	GuildCraftRecipeBrandMaterialConditionType_BADGE_2 GuildCraftRecipeBrandMaterialConditionType = "badge-2"
	GuildCraftRecipeBrandMaterialConditionType_BADGE_3 GuildCraftRecipeBrandMaterialConditionType = "badge-3"
	GuildCraftRecipeBrandMaterialConditionType_BADGE_APPEARANCE GuildCraftRecipeBrandMaterialConditionType = "badge-appearance"
	GuildCraftRecipeBrandMaterialConditionType_ACCESSORY_ENCHANT_GEM GuildCraftRecipeBrandMaterialConditionType = "accessory-enchant-gem"
	GuildCraftRecipeBrandMaterialConditionType_RING_ENCHANT_GEM_1 GuildCraftRecipeBrandMaterialConditionType = "ring-enchant-gem-1"
	GuildCraftRecipeBrandMaterialConditionType_RING_ENCHANT_GEM_2 GuildCraftRecipeBrandMaterialConditionType = "ring-enchant-gem-2"
	GuildCraftRecipeBrandMaterialConditionType_RING_ENCHANT_GEM_3 GuildCraftRecipeBrandMaterialConditionType = "ring-enchant-gem-3"
	GuildCraftRecipeBrandMaterialConditionType_EARRING_ENCHANT_GEM_1 GuildCraftRecipeBrandMaterialConditionType = "earring-enchant-gem-1"
	GuildCraftRecipeBrandMaterialConditionType_EARRING_ENCHANT_GEM_2 GuildCraftRecipeBrandMaterialConditionType = "earring-enchant-gem-2"
	GuildCraftRecipeBrandMaterialConditionType_EARRING_ENCHANT_GEM_3 GuildCraftRecipeBrandMaterialConditionType = "earring-enchant-gem-3"
	GuildCraftRecipeBrandMaterialConditionType_NECKLACE_ENCHANT_GEM_1 GuildCraftRecipeBrandMaterialConditionType = "necklace-enchant-gem-1"
	GuildCraftRecipeBrandMaterialConditionType_NECKLACE_ENCHANT_GEM_2 GuildCraftRecipeBrandMaterialConditionType = "necklace-enchant-gem-2"
	GuildCraftRecipeBrandMaterialConditionType_NECKLACE_ENCHANT_GEM_3 GuildCraftRecipeBrandMaterialConditionType = "necklace-enchant-gem-3"
	GuildCraftRecipeBrandMaterialConditionType_BELT_ENCHANT_GEM_1 GuildCraftRecipeBrandMaterialConditionType = "belt-enchant-gem-1"
	GuildCraftRecipeBrandMaterialConditionType_BELT_ENCHANT_GEM_2 GuildCraftRecipeBrandMaterialConditionType = "belt-enchant-gem-2"
	GuildCraftRecipeBrandMaterialConditionType_BELT_ENCHANT_GEM_3 GuildCraftRecipeBrandMaterialConditionType = "belt-enchant-gem-3"
	GuildCraftRecipeBrandMaterialConditionType_BRACELET_ENCHANT_GEM_1 GuildCraftRecipeBrandMaterialConditionType = "bracelet-enchant-gem-1"
	GuildCraftRecipeBrandMaterialConditionType_BRACELET_ENCHANT_GEM_2 GuildCraftRecipeBrandMaterialConditionType = "bracelet-enchant-gem-2"
	GuildCraftRecipeBrandMaterialConditionType_BRACELET_ENCHANT_GEM_3 GuildCraftRecipeBrandMaterialConditionType = "bracelet-enchant-gem-3"
	GuildCraftRecipeBrandMaterialConditionType_GLOVES_ENCHANT_GEM_1 GuildCraftRecipeBrandMaterialConditionType = "gloves-enchant-gem-1"
	GuildCraftRecipeBrandMaterialConditionType_GLOVES_ENCHANT_GEM_2 GuildCraftRecipeBrandMaterialConditionType = "gloves-enchant-gem-2"
	GuildCraftRecipeBrandMaterialConditionType_GLOVES_ENCHANT_GEM_3 GuildCraftRecipeBrandMaterialConditionType = "gloves-enchant-gem-3"
	GuildCraftRecipeBrandMaterialConditionType_INSTRUMENT GuildCraftRecipeBrandMaterialConditionType = "instrument"
	GuildCraftRecipeBrandMaterialConditionType_ARMLET_1 GuildCraftRecipeBrandMaterialConditionType = "armlet-1"
	GuildCraftRecipeBrandMaterialConditionType_ARMLET_2 GuildCraftRecipeBrandMaterialConditionType = "armlet-2"
)

func (t *GuildCraftRecipeBrandMaterialConditionType) UnmarshalText(text []byte) error {
	*t = GuildCraftRecipeBrandMaterialConditionType(string(text))
	return nil
}


// GuildCraftRecipeResultReceiveType 枚举类型定义
type GuildCraftRecipeResultReceiveType string

const (
	GuildCraftRecipeResultReceiveType_AUTHORIZED GuildCraftRecipeResultReceiveType = "authorized"
	GuildCraftRecipeResultReceiveType_SPECIFIED GuildCraftRecipeResultReceiveType = "specified"
)

func (t *GuildCraftRecipeResultReceiveType) UnmarshalText(text []byte) error {
	*t = GuildCraftRecipeResultReceiveType(string(text))
	return nil
}


// GuildCraftRecipeUseState 枚举类型定义
type GuildCraftRecipeUseState string

const (
	GuildCraftRecipeUseState_NONE GuildCraftRecipeUseState = "none"
	GuildCraftRecipeUseState_NO_MORE_USE GuildCraftRecipeUseState = "no-more-use"
	GuildCraftRecipeUseState_IN_USE GuildCraftRecipeUseState = "in-use"
)

func (t *GuildCraftRecipeUseState) UnmarshalText(text []byte) error {
	*t = GuildCraftRecipeUseState(string(text))
	return nil
}

