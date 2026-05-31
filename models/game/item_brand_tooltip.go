package game

import (
	"bnszs-data/models"
)

// ItemBrandTooltip 模型
type ItemBrandTooltip struct {
	models.Record
	BrandId             int32 `bns:"brand-id;key:true;required:true;min:-2147483647" json:"brand-id" xml:"brand-id,attr"`
	ItemConditionType   ItemBrandTooltipItemConditionType `bns:"item-condition-type;key:true;required:true;max:0" json:"item-condition-type" xml:"item-condition-type,attr"`
	Name2               string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	GameCategory3       ItemBrandTooltipGameCategory3 `bns:"game-category-3;required:true;max:0" json:"game-category-3" xml:"game-category-3,attr"`
	ItemGrade           int8 `bns:"item-grade;min:1;max:9;default:1" json:"item-grade" xml:"item-grade,attr"`
	EquipLevel          int8 `bns:"equip-level;min:1;max:100;default:1" json:"equip-level" xml:"equip-level,attr"`
	EquipMasteryLevel   int8 `bns:"equip-mastery-level;max:100;default:0" json:"equip-mastery-level" xml:"equip-mastery-level,attr"`
	EquipJobCheck       models.JobSeq `bns:"equip-job-check;repeat:4;max:0;default:job-none" json:"equip-job-check" xml:"equip-job-check,attr"`
	EquipSex            ItemBrandTooltipEquipSex `bns:"equip-sex;max:0;default:all" json:"equip-sex" xml:"equip-sex,attr"`
	EquipRace           ItemBrandTooltipEquipRace `bns:"equip-race;max:0;default:all" json:"equip-race" xml:"equip-race,attr"`
	EquipSoloDuelGrade  int8 `bns:"equip-solo-duel-grade;min:-128;max:127;default:0" json:"equip-solo-duel-grade" xml:"equip-solo-duel-grade,attr"`
	EquipTeamDuelGrade  int8 `bns:"equip-team-duel-grade;min:-128;max:127;default:0" json:"equip-team-duel-grade" xml:"equip-team-duel-grade,attr"`
	Icon                models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	TagIcon             models.Icon `bns:"tag-icon;max:32767" json:"tag-icon" xml:"tag-icon,attr"`
	TagIconGrade        models.Icon `bns:"tag-icon-grade;max:32767" json:"tag-icon-grade" xml:"tag-icon-grade,attr"`
	MainInfo            string `bns:"main-info;max:0" json:"main-info" xml:"main-info,attr"`
	SubInfo             string `bns:"sub-info;max:0" json:"sub-info" xml:"sub-info,attr"`
	Description2        string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	Description4Title   string `bns:"description4-title;max:0" json:"description4-title" xml:"description4-title,attr"`
	Description5Title   string `bns:"description5-title;max:0" json:"description5-title" xml:"description5-title,attr"`
	Description6Title   string `bns:"description6-title;max:0" json:"description6-title" xml:"description6-title,attr"`
	Description4        string `bns:"description4;max:0" json:"description4" xml:"description4,attr"`
	Description5        string `bns:"description5;max:0" json:"description5" xml:"description5,attr"`
	Description6        string `bns:"description6;max:0" json:"description6" xml:"description6,attr"`
	StoreDescription    string `bns:"store-description;max:0" json:"store-description" xml:"store-description,attr"`
	TitleItem           string `bns:"title-item;max:0" json:"title-item" xml:"title-item,attr"`
	ShowRelatedItem     bool `bns:"show-related-item;max:0;default:n" json:"show-related-item" xml:"show-related-item,attr"`
	RelatedItem         []string `bns:"related-item;repeat:30;max:0" json:"related-item" xml:"related-item,attr"`
}

// 指定表名
func (ItemBrandTooltip) TableName() string {
	return "ItemBrandTooltipData.xml"
}

// 指定版本
func (ItemBrandTooltip) TableVersion() string {
	return "0.10"
}


// ItemBrandTooltipItemConditionType 枚举类型定义
type ItemBrandTooltipItemConditionType string

const (
	ItemBrandTooltipItemConditionType_NONE ItemBrandTooltipItemConditionType = "none"
	ItemBrandTooltipItemConditionType_ALL ItemBrandTooltipItemConditionType = "all"
	ItemBrandTooltipItemConditionType_WEAPON ItemBrandTooltipItemConditionType = "weapon"
	ItemBrandTooltipItemConditionType_SWORD ItemBrandTooltipItemConditionType = "sword"
	ItemBrandTooltipItemConditionType_BLADE_MASTER_SWORD ItemBrandTooltipItemConditionType = "blade-master-sword"
	ItemBrandTooltipItemConditionType_LYN_SWORD ItemBrandTooltipItemConditionType = "lyn-sword"
	ItemBrandTooltipItemConditionType_GAUNTLET ItemBrandTooltipItemConditionType = "gauntlet"
	ItemBrandTooltipItemConditionType_STAFF ItemBrandTooltipItemConditionType = "staff"
	ItemBrandTooltipItemConditionType_AURA_BANGLE ItemBrandTooltipItemConditionType = "aura-bangle"
	ItemBrandTooltipItemConditionType_DAGGER ItemBrandTooltipItemConditionType = "dagger"
	ItemBrandTooltipItemConditionType_AXE ItemBrandTooltipItemConditionType = "axe"
	ItemBrandTooltipItemConditionType_ACCESSORY ItemBrandTooltipItemConditionType = "accessory"
	ItemBrandTooltipItemConditionType_RING ItemBrandTooltipItemConditionType = "ring"
	ItemBrandTooltipItemConditionType_EARRING ItemBrandTooltipItemConditionType = "earring"
	ItemBrandTooltipItemConditionType_NECKLACE ItemBrandTooltipItemConditionType = "necklace"
	ItemBrandTooltipItemConditionType_BELT ItemBrandTooltipItemConditionType = "belt"
	ItemBrandTooltipItemConditionType_BRACELET ItemBrandTooltipItemConditionType = "bracelet"
	ItemBrandTooltipItemConditionType_SOUL ItemBrandTooltipItemConditionType = "soul"
	ItemBrandTooltipItemConditionType_ASSASSIN_DAGGER ItemBrandTooltipItemConditionType = "assassin-dagger"
	ItemBrandTooltipItemConditionType_WARLOCK_DAGGER ItemBrandTooltipItemConditionType = "warlock-dagger"
	ItemBrandTooltipItemConditionType_GEM_1 ItemBrandTooltipItemConditionType = "gem-1"
	ItemBrandTooltipItemConditionType_GEM_2 ItemBrandTooltipItemConditionType = "gem-2"
	ItemBrandTooltipItemConditionType_GEM_3 ItemBrandTooltipItemConditionType = "gem-3"
	ItemBrandTooltipItemConditionType_GEM_4 ItemBrandTooltipItemConditionType = "gem-4"
	ItemBrandTooltipItemConditionType_GEM_5 ItemBrandTooltipItemConditionType = "gem-5"
	ItemBrandTooltipItemConditionType_GEM_6 ItemBrandTooltipItemConditionType = "gem-6"
	ItemBrandTooltipItemConditionType_GEM_7 ItemBrandTooltipItemConditionType = "gem-7"
	ItemBrandTooltipItemConditionType_GEM_8 ItemBrandTooltipItemConditionType = "gem-8"
	ItemBrandTooltipItemConditionType_SOUL_2 ItemBrandTooltipItemConditionType = "soul-2"
	ItemBrandTooltipItemConditionType_GLOVES ItemBrandTooltipItemConditionType = "gloves"
	ItemBrandTooltipItemConditionType_PET_1 ItemBrandTooltipItemConditionType = "pet-1"
	ItemBrandTooltipItemConditionType_PET_2 ItemBrandTooltipItemConditionType = "pet-2"
	ItemBrandTooltipItemConditionType_KUNG_FU_FIGHTER_GAUNTLET ItemBrandTooltipItemConditionType = "kung-fu-fighter-gauntlet"
	ItemBrandTooltipItemConditionType_SOUL_FIGHTER_GAUNTLET ItemBrandTooltipItemConditionType = "soul-fighter-gauntlet"
	ItemBrandTooltipItemConditionType_SHOOTER_GUN ItemBrandTooltipItemConditionType = "shooter-gun"
	ItemBrandTooltipItemConditionType_RUNE_1 ItemBrandTooltipItemConditionType = "rune-1"
	ItemBrandTooltipItemConditionType_RUNE_2 ItemBrandTooltipItemConditionType = "rune-2"
	ItemBrandTooltipItemConditionType_WEAPON_ENCHANT_GEM ItemBrandTooltipItemConditionType = "weapon-enchant-gem"
	ItemBrandTooltipItemConditionType_WEAPON_ENCHANT_GEM_1 ItemBrandTooltipItemConditionType = "weapon-enchant-gem-1"
	ItemBrandTooltipItemConditionType_WEAPON_ENCHANT_GEM_2 ItemBrandTooltipItemConditionType = "weapon-enchant-gem-2"
	ItemBrandTooltipItemConditionType_GREAT_SWORD ItemBrandTooltipItemConditionType = "great-sword"
	ItemBrandTooltipItemConditionType_LONG_BOW ItemBrandTooltipItemConditionType = "long-bow"
	ItemBrandTooltipItemConditionType_SPEAR ItemBrandTooltipItemConditionType = "spear"
	ItemBrandTooltipItemConditionType_ORB ItemBrandTooltipItemConditionType = "orb"
	ItemBrandTooltipItemConditionType_DUAL_BLADE ItemBrandTooltipItemConditionType = "dual-blade"
	ItemBrandTooltipItemConditionType_NOVA ItemBrandTooltipItemConditionType = "nova"
	ItemBrandTooltipItemConditionType_BADGE_1 ItemBrandTooltipItemConditionType = "badge-1"
	ItemBrandTooltipItemConditionType_BADGE_2 ItemBrandTooltipItemConditionType = "badge-2"
	ItemBrandTooltipItemConditionType_BADGE_3 ItemBrandTooltipItemConditionType = "badge-3"
	ItemBrandTooltipItemConditionType_BADGE_APPEARANCE ItemBrandTooltipItemConditionType = "badge-appearance"
	ItemBrandTooltipItemConditionType_ACCESSORY_ENCHANT_GEM ItemBrandTooltipItemConditionType = "accessory-enchant-gem"
	ItemBrandTooltipItemConditionType_RING_ENCHANT_GEM_1 ItemBrandTooltipItemConditionType = "ring-enchant-gem-1"
	ItemBrandTooltipItemConditionType_RING_ENCHANT_GEM_2 ItemBrandTooltipItemConditionType = "ring-enchant-gem-2"
	ItemBrandTooltipItemConditionType_RING_ENCHANT_GEM_3 ItemBrandTooltipItemConditionType = "ring-enchant-gem-3"
	ItemBrandTooltipItemConditionType_EARRING_ENCHANT_GEM_1 ItemBrandTooltipItemConditionType = "earring-enchant-gem-1"
	ItemBrandTooltipItemConditionType_EARRING_ENCHANT_GEM_2 ItemBrandTooltipItemConditionType = "earring-enchant-gem-2"
	ItemBrandTooltipItemConditionType_EARRING_ENCHANT_GEM_3 ItemBrandTooltipItemConditionType = "earring-enchant-gem-3"
	ItemBrandTooltipItemConditionType_NECKLACE_ENCHANT_GEM_1 ItemBrandTooltipItemConditionType = "necklace-enchant-gem-1"
	ItemBrandTooltipItemConditionType_NECKLACE_ENCHANT_GEM_2 ItemBrandTooltipItemConditionType = "necklace-enchant-gem-2"
	ItemBrandTooltipItemConditionType_NECKLACE_ENCHANT_GEM_3 ItemBrandTooltipItemConditionType = "necklace-enchant-gem-3"
	ItemBrandTooltipItemConditionType_BELT_ENCHANT_GEM_1 ItemBrandTooltipItemConditionType = "belt-enchant-gem-1"
	ItemBrandTooltipItemConditionType_BELT_ENCHANT_GEM_2 ItemBrandTooltipItemConditionType = "belt-enchant-gem-2"
	ItemBrandTooltipItemConditionType_BELT_ENCHANT_GEM_3 ItemBrandTooltipItemConditionType = "belt-enchant-gem-3"
	ItemBrandTooltipItemConditionType_BRACELET_ENCHANT_GEM_1 ItemBrandTooltipItemConditionType = "bracelet-enchant-gem-1"
	ItemBrandTooltipItemConditionType_BRACELET_ENCHANT_GEM_2 ItemBrandTooltipItemConditionType = "bracelet-enchant-gem-2"
	ItemBrandTooltipItemConditionType_BRACELET_ENCHANT_GEM_3 ItemBrandTooltipItemConditionType = "bracelet-enchant-gem-3"
	ItemBrandTooltipItemConditionType_GLOVES_ENCHANT_GEM_1 ItemBrandTooltipItemConditionType = "gloves-enchant-gem-1"
	ItemBrandTooltipItemConditionType_GLOVES_ENCHANT_GEM_2 ItemBrandTooltipItemConditionType = "gloves-enchant-gem-2"
	ItemBrandTooltipItemConditionType_GLOVES_ENCHANT_GEM_3 ItemBrandTooltipItemConditionType = "gloves-enchant-gem-3"
	ItemBrandTooltipItemConditionType_INSTRUMENT ItemBrandTooltipItemConditionType = "instrument"
	ItemBrandTooltipItemConditionType_ARMLET_1 ItemBrandTooltipItemConditionType = "armlet-1"
	ItemBrandTooltipItemConditionType_ARMLET_2 ItemBrandTooltipItemConditionType = "armlet-2"
)

func (t *ItemBrandTooltipItemConditionType) UnmarshalText(text []byte) error {
	*t = ItemBrandTooltipItemConditionType(string(text))
	return nil
}


// ItemBrandTooltipGameCategory3 枚举类型定义
type ItemBrandTooltipGameCategory3 string

const (
	ItemBrandTooltipGameCategory3_NONE ItemBrandTooltipGameCategory3 = "none"
	ItemBrandTooltipGameCategory3_SWORD ItemBrandTooltipGameCategory3 = "sword"
	ItemBrandTooltipGameCategory3_GAUNTLET ItemBrandTooltipGameCategory3 = "gauntlet"
	ItemBrandTooltipGameCategory3_AURA_BANGLE ItemBrandTooltipGameCategory3 = "aura-bangle"
	ItemBrandTooltipGameCategory3_AXE ItemBrandTooltipGameCategory3 = "axe"
	ItemBrandTooltipGameCategory3_DAGGER ItemBrandTooltipGameCategory3 = "dagger"
	ItemBrandTooltipGameCategory3_STAFF ItemBrandTooltipGameCategory3 = "staff"
	ItemBrandTooltipGameCategory3_LYN_SWORD ItemBrandTooltipGameCategory3 = "lyn-sword"
	ItemBrandTooltipGameCategory3_WARLOCK_DAGGER ItemBrandTooltipGameCategory3 = "warlock-dagger"
	ItemBrandTooltipGameCategory3_SOUL_FIGHTER_GAUNTLET ItemBrandTooltipGameCategory3 = "soul-fighter-gauntlet"
	ItemBrandTooltipGameCategory3_GUN ItemBrandTooltipGameCategory3 = "gun"
	ItemBrandTooltipGameCategory3_GREAT_SWORD ItemBrandTooltipGameCategory3 = "great-sword"
	ItemBrandTooltipGameCategory3_LONG_BOW ItemBrandTooltipGameCategory3 = "long-bow"
	ItemBrandTooltipGameCategory3_SPEAR ItemBrandTooltipGameCategory3 = "spear"
	ItemBrandTooltipGameCategory3_ORB ItemBrandTooltipGameCategory3 = "orb"
	ItemBrandTooltipGameCategory3_DUAL_BLADE ItemBrandTooltipGameCategory3 = "dual-blade"
	ItemBrandTooltipGameCategory3_INSTRUMENT ItemBrandTooltipGameCategory3 = "instrument"
	ItemBrandTooltipGameCategory3_NECKLACE ItemBrandTooltipGameCategory3 = "necklace"
	ItemBrandTooltipGameCategory3_RING ItemBrandTooltipGameCategory3 = "ring"
	ItemBrandTooltipGameCategory3_EARRING ItemBrandTooltipGameCategory3 = "earring"
	ItemBrandTooltipGameCategory3_BRACELET ItemBrandTooltipGameCategory3 = "bracelet"
	ItemBrandTooltipGameCategory3_BELT ItemBrandTooltipGameCategory3 = "belt"
	ItemBrandTooltipGameCategory3_GLOVES ItemBrandTooltipGameCategory3 = "gloves"
	ItemBrandTooltipGameCategory3_SOUL ItemBrandTooltipGameCategory3 = "soul"
	ItemBrandTooltipGameCategory3_SOUL_2 ItemBrandTooltipGameCategory3 = "soul-2"
	ItemBrandTooltipGameCategory3_RUNE_1 ItemBrandTooltipGameCategory3 = "rune-1"
	ItemBrandTooltipGameCategory3_RUNE_2 ItemBrandTooltipGameCategory3 = "rune-2"
	ItemBrandTooltipGameCategory3_PET ItemBrandTooltipGameCategory3 = "pet"
	ItemBrandTooltipGameCategory3_NOVA ItemBrandTooltipGameCategory3 = "nova"
	ItemBrandTooltipGameCategory3_VEHICLE ItemBrandTooltipGameCategory3 = "vehicle"
	ItemBrandTooltipGameCategory3_NORMAL_STATE_APPEARANCE ItemBrandTooltipGameCategory3 = "normal-state-appearance"
	ItemBrandTooltipGameCategory3_IDLE_STATE_APPEARANCE ItemBrandTooltipGameCategory3 = "idle-state-appearance"
	ItemBrandTooltipGameCategory3_CHATTING_SYMBOL ItemBrandTooltipGameCategory3 = "chatting-symbol"
	ItemBrandTooltipGameCategory3_PORTRAIT_APPEARANCE ItemBrandTooltipGameCategory3 = "portrait-appearance"
	ItemBrandTooltipGameCategory3_HYPERMOVE_APPEARANCE ItemBrandTooltipGameCategory3 = "hypermove-appearance"
	ItemBrandTooltipGameCategory3_NAME_PLATE_APPEARANCE ItemBrandTooltipGameCategory3 = "name-plate-appearance"
	ItemBrandTooltipGameCategory3_SPEECH_BUBBLE_APPEARANCE ItemBrandTooltipGameCategory3 = "speech-bubble-appearance"
	ItemBrandTooltipGameCategory3_TALK_SOCIAL ItemBrandTooltipGameCategory3 = "talk-social"
	ItemBrandTooltipGameCategory3_ARMLET_1 ItemBrandTooltipGameCategory3 = "armlet-1"
	ItemBrandTooltipGameCategory3_ARMLET_2 ItemBrandTooltipGameCategory3 = "armlet-2"
	ItemBrandTooltipGameCategory3_COSTUME ItemBrandTooltipGameCategory3 = "costume"
	ItemBrandTooltipGameCategory3_HEAD_ATTACH ItemBrandTooltipGameCategory3 = "head-attach"
	ItemBrandTooltipGameCategory3_FACE_ATTACH ItemBrandTooltipGameCategory3 = "face-attach"
	ItemBrandTooltipGameCategory3_COSTUME_ATTACH ItemBrandTooltipGameCategory3 = "costume-attach"
	ItemBrandTooltipGameCategory3_SUMMONED_PET_COSTUME ItemBrandTooltipGameCategory3 = "summoned-pet-costume"
	ItemBrandTooltipGameCategory3_SUMMONED_PET_HAT ItemBrandTooltipGameCategory3 = "summoned-pet-hat"
	ItemBrandTooltipGameCategory3_SUMMONED_PET_ATTACH ItemBrandTooltipGameCategory3 = "summoned-pet-attach"
	ItemBrandTooltipGameCategory3_GAM1 ItemBrandTooltipGameCategory3 = "gam1"
	ItemBrandTooltipGameCategory3_GAN2 ItemBrandTooltipGameCategory3 = "gan2"
	ItemBrandTooltipGameCategory3_JIN3 ItemBrandTooltipGameCategory3 = "jin3"
	ItemBrandTooltipGameCategory3_SON4 ItemBrandTooltipGameCategory3 = "son4"
	ItemBrandTooltipGameCategory3_RI5 ItemBrandTooltipGameCategory3 = "ri5"
	ItemBrandTooltipGameCategory3_GON6 ItemBrandTooltipGameCategory3 = "gon6"
	ItemBrandTooltipGameCategory3_TAE7 ItemBrandTooltipGameCategory3 = "tae7"
	ItemBrandTooltipGameCategory3_GEON8 ItemBrandTooltipGameCategory3 = "geon8"
	ItemBrandTooltipGameCategory3_SYNTHESIS_GEM ItemBrandTooltipGameCategory3 = "synthesis-gem"
	ItemBrandTooltipGameCategory3_FEED_GEM ItemBrandTooltipGameCategory3 = "feed-gem"
	ItemBrandTooltipGameCategory3_DIAMOND ItemBrandTooltipGameCategory3 = "diamond"
	ItemBrandTooltipGameCategory3_RUBY ItemBrandTooltipGameCategory3 = "ruby"
	ItemBrandTooltipGameCategory3_TOPAZ ItemBrandTooltipGameCategory3 = "topaz"
	ItemBrandTooltipGameCategory3_SAPPHIRE ItemBrandTooltipGameCategory3 = "sapphire"
	ItemBrandTooltipGameCategory3_JADE ItemBrandTooltipGameCategory3 = "jade"
	ItemBrandTooltipGameCategory3_EMERALD ItemBrandTooltipGameCategory3 = "emerald"
	ItemBrandTooltipGameCategory3_AMETHYST ItemBrandTooltipGameCategory3 = "amethyst"
	ItemBrandTooltipGameCategory3_AQUAMARINE ItemBrandTooltipGameCategory3 = "aquamarine"
	ItemBrandTooltipGameCategory3_AMBER ItemBrandTooltipGameCategory3 = "amber"
	ItemBrandTooltipGameCategory3_OBSIDIAN ItemBrandTooltipGameCategory3 = "obsidian"
	ItemBrandTooltipGameCategory3_GARNET ItemBrandTooltipGameCategory3 = "garnet"
	ItemBrandTooltipGameCategory3_RUBY_TOPAZ ItemBrandTooltipGameCategory3 = "ruby-topaz"
	ItemBrandTooltipGameCategory3_RUBY_SAPPHIRE ItemBrandTooltipGameCategory3 = "ruby-sapphire"
	ItemBrandTooltipGameCategory3_RUBY_JADE ItemBrandTooltipGameCategory3 = "ruby-jade"
	ItemBrandTooltipGameCategory3_RUBY_AMETHYST ItemBrandTooltipGameCategory3 = "ruby-amethyst"
	ItemBrandTooltipGameCategory3_RUBY_EMERALD ItemBrandTooltipGameCategory3 = "ruby-emerald"
	ItemBrandTooltipGameCategory3_RUBY_DIAMOND ItemBrandTooltipGameCategory3 = "ruby-diamond"
	ItemBrandTooltipGameCategory3_TOPAZ_SAPPHIRE ItemBrandTooltipGameCategory3 = "topaz-sapphire"
	ItemBrandTooltipGameCategory3_TOPAZ_JADE ItemBrandTooltipGameCategory3 = "topaz-jade"
	ItemBrandTooltipGameCategory3_TOPAZ_AMETHYST ItemBrandTooltipGameCategory3 = "topaz-amethyst"
	ItemBrandTooltipGameCategory3_TOPAZ_EMERALD ItemBrandTooltipGameCategory3 = "topaz-emerald"
	ItemBrandTooltipGameCategory3_TOPAZ_DIAMOND ItemBrandTooltipGameCategory3 = "topaz-diamond"
	ItemBrandTooltipGameCategory3_SAPPHIRE_JADE ItemBrandTooltipGameCategory3 = "sapphire-jade"
	ItemBrandTooltipGameCategory3_SAPPHIRE_AMETHYST ItemBrandTooltipGameCategory3 = "sapphire-amethyst"
	ItemBrandTooltipGameCategory3_SAPPHIRE_EMERALD ItemBrandTooltipGameCategory3 = "sapphire-emerald"
	ItemBrandTooltipGameCategory3_SAPPHIRE_DIAMOND ItemBrandTooltipGameCategory3 = "sapphire-diamond"
	ItemBrandTooltipGameCategory3_JADE_AMETHYST ItemBrandTooltipGameCategory3 = "jade-amethyst"
	ItemBrandTooltipGameCategory3_JADE_EMERALD ItemBrandTooltipGameCategory3 = "jade-emerald"
	ItemBrandTooltipGameCategory3_JADE_DIAMOND ItemBrandTooltipGameCategory3 = "jade-diamond"
	ItemBrandTooltipGameCategory3_AMETHYST_EMERALD ItemBrandTooltipGameCategory3 = "amethyst-emerald"
	ItemBrandTooltipGameCategory3_AMETHYST_DIAMOND ItemBrandTooltipGameCategory3 = "amethyst-diamond"
	ItemBrandTooltipGameCategory3_EMERALD_DIAMOND ItemBrandTooltipGameCategory3 = "emerald-diamond"
	ItemBrandTooltipGameCategory3_AQUAMARINE_DIAMOND ItemBrandTooltipGameCategory3 = "aquamarine-diamond"
	ItemBrandTooltipGameCategory3_AMBER_DIAMOND ItemBrandTooltipGameCategory3 = "amber-diamond"
	ItemBrandTooltipGameCategory3_OBSIDIAN_GARNET ItemBrandTooltipGameCategory3 = "obsidian-garnet"
	ItemBrandTooltipGameCategory3_CORUNDUM_WHITE ItemBrandTooltipGameCategory3 = "corundum-white"
	ItemBrandTooltipGameCategory3_CORUNDUM_BLACK ItemBrandTooltipGameCategory3 = "corundum-black"
	ItemBrandTooltipGameCategory3_CORUNDUM_PINK ItemBrandTooltipGameCategory3 = "corundum-pink"
	ItemBrandTooltipGameCategory3_CORUNDUM_YELLOW ItemBrandTooltipGameCategory3 = "corundum-yellow"
	ItemBrandTooltipGameCategory3_CORUNDUM_BLUEGREEN ItemBrandTooltipGameCategory3 = "corundum-bluegreen"
	ItemBrandTooltipGameCategory3_CORUNDUM_BLUE ItemBrandTooltipGameCategory3 = "corundum-blue"
	ItemBrandTooltipGameCategory3_CORUNDUM_AQUAMARINE ItemBrandTooltipGameCategory3 = "corundum-aquamarine"
	ItemBrandTooltipGameCategory3_CORUNDUM_AMBER ItemBrandTooltipGameCategory3 = "corundum-amber"
	ItemBrandTooltipGameCategory3_CORUNDUM_RUBY ItemBrandTooltipGameCategory3 = "corundum-ruby"
	ItemBrandTooltipGameCategory3_CORUNDUM_AMETHYST ItemBrandTooltipGameCategory3 = "corundum-amethyst"
	ItemBrandTooltipGameCategory3_CORUNDUM_JADE ItemBrandTooltipGameCategory3 = "corundum-jade"
	ItemBrandTooltipGameCategory3_SKILL_STONE ItemBrandTooltipGameCategory3 = "skill-stone"
	ItemBrandTooltipGameCategory3_SKILL_STONE_1 ItemBrandTooltipGameCategory3 = "skill-stone-1"
	ItemBrandTooltipGameCategory3_SKILL_STONE_2 ItemBrandTooltipGameCategory3 = "skill-stone-2"
	ItemBrandTooltipGameCategory3_ACCESSORY_STONE ItemBrandTooltipGameCategory3 = "accessory-stone"
	ItemBrandTooltipGameCategory3_WEAPON_SOUL_GEM ItemBrandTooltipGameCategory3 = "weapon-soul-gem"
	ItemBrandTooltipGameCategory3_REGENERATE_POTION ItemBrandTooltipGameCategory3 = "regenerate-potion"
	ItemBrandTooltipGameCategory3_HEAL_POTION ItemBrandTooltipGameCategory3 = "heal-potion"
	ItemBrandTooltipGameCategory3_SECRET_POTION ItemBrandTooltipGameCategory3 = "secret-potion"
	ItemBrandTooltipGameCategory3_DETOX_POTION ItemBrandTooltipGameCategory3 = "detox-potion"
	ItemBrandTooltipGameCategory3_MAGIC_POTION ItemBrandTooltipGameCategory3 = "magic-potion"
	ItemBrandTooltipGameCategory3_HWAN_DAN ItemBrandTooltipGameCategory3 = "hwan-dan"
	ItemBrandTooltipGameCategory3_COOK ItemBrandTooltipGameCategory3 = "cook"
	ItemBrandTooltipGameCategory3_EXP_COOK ItemBrandTooltipGameCategory3 = "exp-cook"
	ItemBrandTooltipGameCategory3_ALCOHOL ItemBrandTooltipGameCategory3 = "alcohol"
	ItemBrandTooltipGameCategory3_NORMAL_REPAIR_TOOL ItemBrandTooltipGameCategory3 = "normal-repair-tool"
	ItemBrandTooltipGameCategory3_URGENCY_REPAIR_TOOL ItemBrandTooltipGameCategory3 = "urgency-repair-tool"
	ItemBrandTooltipGameCategory3_KEY ItemBrandTooltipGameCategory3 = "key"
	ItemBrandTooltipGameCategory3_WEAPON_GEM_MAKE ItemBrandTooltipGameCategory3 = "weapon-gem-make"
	ItemBrandTooltipGameCategory3_FESTIVAL_TOOL ItemBrandTooltipGameCategory3 = "festival-tool"
	ItemBrandTooltipGameCategory3_FISHING_GOODS ItemBrandTooltipGameCategory3 = "fishing-goods"
	ItemBrandTooltipGameCategory3_VOUCHER ItemBrandTooltipGameCategory3 = "voucher"
	ItemBrandTooltipGameCategory3_RESET_TALISMAN ItemBrandTooltipGameCategory3 = "reset-talisman"
	ItemBrandTooltipGameCategory3_REVIVE_TALISMAN ItemBrandTooltipGameCategory3 = "revive-talisman"
	ItemBrandTooltipGameCategory3_PARTY_REVIVE_TALISMAN ItemBrandTooltipGameCategory3 = "party-revive-talisman"
	ItemBrandTooltipGameCategory3_GROWTH_TALISMAN ItemBrandTooltipGameCategory3 = "growth-talisman"
	ItemBrandTooltipGameCategory3_UNSEAL_TALISMAN ItemBrandTooltipGameCategory3 = "unseal-talisman"
	ItemBrandTooltipGameCategory3_SEAL_TALISMAN ItemBrandTooltipGameCategory3 = "seal-talisman"
	ItemBrandTooltipGameCategory3_ESCAPE_TALISMAN ItemBrandTooltipGameCategory3 = "escape-talisman"
	ItemBrandTooltipGameCategory3_BUILD_UP_TALISMAN ItemBrandTooltipGameCategory3 = "build-up-talisman"
	ItemBrandTooltipGameCategory3_VALUABLES ItemBrandTooltipGameCategory3 = "valuables"
	ItemBrandTooltipGameCategory3_WEALTH ItemBrandTooltipGameCategory3 = "wealth"
	ItemBrandTooltipGameCategory3_HOLY_MATERIAL ItemBrandTooltipGameCategory3 = "holy-material"
	ItemBrandTooltipGameCategory3_WEAPON_MATERIAL ItemBrandTooltipGameCategory3 = "weapon-material"
	ItemBrandTooltipGameCategory3_PARTY_BATTLE_MATERIAL ItemBrandTooltipGameCategory3 = "party-battle-material"
	ItemBrandTooltipGameCategory3_RAID_MATERIAL ItemBrandTooltipGameCategory3 = "raid-material"
	ItemBrandTooltipGameCategory3_WEAPON_SEED_MATERIAL ItemBrandTooltipGameCategory3 = "weapon-seed-material"
	ItemBrandTooltipGameCategory3_ACCESSORY_MATERIAL ItemBrandTooltipGameCategory3 = "accessory-material"
	ItemBrandTooltipGameCategory3_SYNTHETIC_MATERIAL ItemBrandTooltipGameCategory3 = "synthetic-material"
	ItemBrandTooltipGameCategory3_WEAPON_EXP ItemBrandTooltipGameCategory3 = "weapon-exp"
	ItemBrandTooltipGameCategory3_ACCESSORY_EXP ItemBrandTooltipGameCategory3 = "accessory-exp"
	ItemBrandTooltipGameCategory3_WEAPON_MAKER ItemBrandTooltipGameCategory3 = "weapon-maker"
	ItemBrandTooltipGameCategory3_TALIS_MAKER ItemBrandTooltipGameCategory3 = "talis-maker"
	ItemBrandTooltipGameCategory3_EQUIP_GEM_MAKER ItemBrandTooltipGameCategory3 = "equip-gem-maker"
	ItemBrandTooltipGameCategory3_ACCESSORY_MAKER ItemBrandTooltipGameCategory3 = "accessory-maker"
	ItemBrandTooltipGameCategory3_MEDICINE_MAKER ItemBrandTooltipGameCategory3 = "medicine-maker"
	ItemBrandTooltipGameCategory3_FOOD_MAKER ItemBrandTooltipGameCategory3 = "food-maker"
	ItemBrandTooltipGameCategory3_COMMON_MAKER ItemBrandTooltipGameCategory3 = "common-maker"
	ItemBrandTooltipGameCategory3_HYPERMOVE_MATERIAL ItemBrandTooltipGameCategory3 = "hypermove-material"
	ItemBrandTooltipGameCategory3_PRODUCTION_MATERIAL ItemBrandTooltipGameCategory3 = "production-material"
	ItemBrandTooltipGameCategory3_CLOTH ItemBrandTooltipGameCategory3 = "cloth"
	ItemBrandTooltipGameCategory3_DRESS_DESIGN ItemBrandTooltipGameCategory3 = "dress-design"
	ItemBrandTooltipGameCategory3_COLOR_MATERIAL ItemBrandTooltipGameCategory3 = "color-material"
	ItemBrandTooltipGameCategory3_PATTERN ItemBrandTooltipGameCategory3 = "pattern"
	ItemBrandTooltipGameCategory3_SPECIAL_MATERIAL ItemBrandTooltipGameCategory3 = "special-material"
	ItemBrandTooltipGameCategory3_NORMAL_MATERIAL ItemBrandTooltipGameCategory3 = "normal-material"
	ItemBrandTooltipGameCategory3_WEAPON_COIN ItemBrandTooltipGameCategory3 = "weapon-coin"
	ItemBrandTooltipGameCategory3_TOKEN ItemBrandTooltipGameCategory3 = "token"
	ItemBrandTooltipGameCategory3_NARYU_COIN ItemBrandTooltipGameCategory3 = "naryu-coin"
	ItemBrandTooltipGameCategory3_PVP_COIN ItemBrandTooltipGameCategory3 = "pvp-coin"
	ItemBrandTooltipGameCategory3_RVR_COIN ItemBrandTooltipGameCategory3 = "rvr-coin"
	ItemBrandTooltipGameCategory3_FESTIVAL_COIN ItemBrandTooltipGameCategory3 = "festival-coin"
	ItemBrandTooltipGameCategory3_HERO_COIN ItemBrandTooltipGameCategory3 = "hero-coin"
	ItemBrandTooltipGameCategory3_SPIRIT_COIN ItemBrandTooltipGameCategory3 = "spirit-coin"
	ItemBrandTooltipGameCategory3_NORMAL_COIN ItemBrandTooltipGameCategory3 = "normal-coin"
	ItemBrandTooltipGameCategory3_SKILL_DEED ItemBrandTooltipGameCategory3 = "skill-deed"
	ItemBrandTooltipGameCategory3_SKILL_TAKE_DEED ItemBrandTooltipGameCategory3 = "skill-take-deed"
	ItemBrandTooltipGameCategory3_TICKET ItemBrandTooltipGameCategory3 = "ticket"
	ItemBrandTooltipGameCategory3_RESET_DEED ItemBrandTooltipGameCategory3 = "reset-deed"
	ItemBrandTooltipGameCategory3_EXTEND_DEED ItemBrandTooltipGameCategory3 = "extend-deed"
	ItemBrandTooltipGameCategory3_EXCHANGE_DEED ItemBrandTooltipGameCategory3 = "exchange-deed"
	ItemBrandTooltipGameCategory3_SWITCH_DEED ItemBrandTooltipGameCategory3 = "switch-deed"
	ItemBrandTooltipGameCategory3_NORMAL_DEED ItemBrandTooltipGameCategory3 = "normal-deed"
	ItemBrandTooltipGameCategory3_GUILD_DEED ItemBrandTooltipGameCategory3 = "guild-deed"
	ItemBrandTooltipGameCategory3_QUEST_START ItemBrandTooltipGameCategory3 = "quest-start"
	ItemBrandTooltipGameCategory3_QUEST_VIRTUAL ItemBrandTooltipGameCategory3 = "quest-virtual"
	ItemBrandTooltipGameCategory3_CHACK_ITEM ItemBrandTooltipGameCategory3 = "chack-item"
	ItemBrandTooltipGameCategory3_SUNDRY_ITEM ItemBrandTooltipGameCategory3 = "sundry-item"
	ItemBrandTooltipGameCategory3_NORMAL_WEAPON_BOX ItemBrandTooltipGameCategory3 = "normal-weapon-box"
	ItemBrandTooltipGameCategory3_SHAPE_WEAPON_BOX ItemBrandTooltipGameCategory3 = "shape-weapon-box"
	ItemBrandTooltipGameCategory3_NORMAL_ACCESSORY_BOX ItemBrandTooltipGameCategory3 = "normal-accessory-box"
	ItemBrandTooltipGameCategory3_NORMAL_DRESS_BOX ItemBrandTooltipGameCategory3 = "normal-dress-box"
	ItemBrandTooltipGameCategory3_NORMAL_EQUIP_GEM_BOX ItemBrandTooltipGameCategory3 = "normal-equip-gem-box"
	ItemBrandTooltipGameCategory3_NORMAL_WEAPON_GEM_BOX ItemBrandTooltipGameCategory3 = "normal-weapon-gem-box"
	ItemBrandTooltipGameCategory3_NORMAL_MATERIAL_BOX ItemBrandTooltipGameCategory3 = "normal-material-box"
	ItemBrandTooltipGameCategory3_NORMAL_BOOTY_BOX ItemBrandTooltipGameCategory3 = "normal-booty-box"
	ItemBrandTooltipGameCategory3_NORMAL_ETC_BOX ItemBrandTooltipGameCategory3 = "normal-etc-box"
	ItemBrandTooltipGameCategory3_BADGE_1_PREMIUM ItemBrandTooltipGameCategory3 = "badge-1-premium"
	ItemBrandTooltipGameCategory3_BADGE_2_PREMIUM ItemBrandTooltipGameCategory3 = "badge-2-premium"
	ItemBrandTooltipGameCategory3_BADGE_3_PREMIUM ItemBrandTooltipGameCategory3 = "badge-3-premium"
	ItemBrandTooltipGameCategory3_BADGE_1_NORMAL ItemBrandTooltipGameCategory3 = "badge-1-normal"
	ItemBrandTooltipGameCategory3_BADGE_2_NORMAL ItemBrandTooltipGameCategory3 = "badge-2-normal"
	ItemBrandTooltipGameCategory3_BADGE_3_NORMAL ItemBrandTooltipGameCategory3 = "badge-3-normal"
	ItemBrandTooltipGameCategory3_BADGE_APPEARANCE ItemBrandTooltipGameCategory3 = "badge-appearance"
	ItemBrandTooltipGameCategory3_FUSION_MATERIAL ItemBrandTooltipGameCategory3 = "fusion-material"
	ItemBrandTooltipGameCategory3_CARD ItemBrandTooltipGameCategory3 = "card"
	ItemBrandTooltipGameCategory3_AQUAMARINE_AMBER ItemBrandTooltipGameCategory3 = "aquamarine-amber"
	ItemBrandTooltipGameCategory3_RELIC_1 ItemBrandTooltipGameCategory3 = "relic-1"
	ItemBrandTooltipGameCategory3_STAR_STONE ItemBrandTooltipGameCategory3 = "star-stone"
	ItemBrandTooltipGameCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT ItemBrandTooltipGameCategory3 = "skill-train-by-item-extract"
)

func (t *ItemBrandTooltipGameCategory3) UnmarshalText(text []byte) error {
	*t = ItemBrandTooltipGameCategory3(string(text))
	return nil
}


// ItemBrandTooltipEquipSex 枚举类型定义
type ItemBrandTooltipEquipSex string

const (
	ItemBrandTooltipEquipSex_NONE ItemBrandTooltipEquipSex = "none"
	ItemBrandTooltipEquipSex_ALL ItemBrandTooltipEquipSex = "all"
	ItemBrandTooltipEquipSex_MALE ItemBrandTooltipEquipSex = "male"
	ItemBrandTooltipEquipSex_FEMALE ItemBrandTooltipEquipSex = "female"
)

func (t *ItemBrandTooltipEquipSex) UnmarshalText(text []byte) error {
	*t = ItemBrandTooltipEquipSex(string(text))
	return nil
}


// ItemBrandTooltipEquipRace 枚举类型定义
type ItemBrandTooltipEquipRace string

const (
	ItemBrandTooltipEquipRace_NONE ItemBrandTooltipEquipRace = "none"
	ItemBrandTooltipEquipRace_ALL ItemBrandTooltipEquipRace = "all"
	ItemBrandTooltipEquipRace_JIN ItemBrandTooltipEquipRace = "jin"
	ItemBrandTooltipEquipRace_GON ItemBrandTooltipEquipRace = "gon"
	ItemBrandTooltipEquipRace_LYN ItemBrandTooltipEquipRace = "lyn"
	ItemBrandTooltipEquipRace_KUN ItemBrandTooltipEquipRace = "kun"
	ItemBrandTooltipEquipRace_SUMMONED_ALL ItemBrandTooltipEquipRace = "summoned-all"
	ItemBrandTooltipEquipRace_SUMMONED_CAT ItemBrandTooltipEquipRace = "summoned-cat"
)

func (t *ItemBrandTooltipEquipRace) UnmarshalText(text []byte) error {
	*t = ItemBrandTooltipEquipRace(string(text))
	return nil
}

