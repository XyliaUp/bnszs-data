package game

import (
	"bnszs-data/models"
)

// ItemBuyPrice 模型
type ItemBuyPrice struct {
	models.Record
	Alias                                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                            ItemBuyPricePublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Money                                int32 `bns:"money;max:100000000;default:0" json:"money" xml:"money,attr"`
	RequiredItembrand                    string `bns:"required-itembrand;max:0" json:"required-itembrand" xml:"required-itembrand,attr"`
	RequiredItembrandConditionType       ItemBuyPriceRequiredItembrandConditionType `bns:"required-itembrand-condition-type;max:0;default:all" json:"required-itembrand-condition-type" xml:"required-itembrand-condition-type,attr"`
	RequiredItem                         []string `bns:"required-item;repeat:4;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount                    []int16 `bns:"required-item-count;repeat:4;max:30000;default:0" json:"required-item-count" xml:"required-item-count,attr"`
	RequiredFactionScore                 int32 `bns:"required-faction-score;max:100000;default:0" json:"required-faction-score" xml:"required-faction-score,attr"`
	RequiredDuelPoint                    int32 `bns:"required-duel-point;max:100000;default:0" json:"required-duel-point" xml:"required-duel-point,attr"`
	RequiredPartyBattlePoint             int32 `bns:"required-party-battle-point;max:100000;default:0" json:"required-party-battle-point" xml:"required-party-battle-point,attr"`
	RequiredFieldPlayPoint               int32 `bns:"required-field-play-point;max:100000;default:0" json:"required-field-play-point" xml:"required-field-play-point,attr"`
	RequiredLifeContentsPoint            int32 `bns:"required-life-contents-point;max:100000;default:0" json:"required-life-contents-point" xml:"required-life-contents-point,attr"`
	RequiredAchievementScore             int32 `bns:"required-achievement-score;max:3000000;default:0" json:"required-achievement-score" xml:"required-achievement-score,attr"`
	RequiredAchievementId                int32 `bns:"required-achievement-id;min:-2147483647;default:0" json:"required-achievement-id" xml:"required-achievement-id,attr"`
	RequiredAchievementStepMin           int16 `bns:"required-achievement-step-min;min:-32768;max:32767;default:0" json:"required-achievement-step-min" xml:"required-achievement-step-min,attr"`
	FactionLevel                         int16 `bns:"faction-level;min:-32768;max:32767;default:0" json:"faction-level" xml:"faction-level,attr"`
	CheckSoloDuelGrade                   int8 `bns:"check-solo-duel-grade;min:-128;max:127;default:0" json:"check-solo-duel-grade" xml:"check-solo-duel-grade,attr"`
	CheckTeamDuelGrade                   int8 `bns:"check-team-duel-grade;min:-128;max:127;default:0" json:"check-team-duel-grade" xml:"check-team-duel-grade,attr"`
	CheckBattleFieldGradeOccupationWar   int8 `bns:"check-battle-field-grade-occupation-war;min:-128;max:127;default:0" json:"check-battle-field-grade-occupation-war" xml:"check-battle-field-grade-occupation-war,attr"`
	CheckBattleFieldGradeCaptureTheFlag  int8 `bns:"check-battle-field-grade-capture-the-flag;min:-128;max:127;default:0" json:"check-battle-field-grade-capture-the-flag" xml:"check-battle-field-grade-capture-the-flag,attr"`
	CheckBattleFieldGradeLeadTheBall     int8 `bns:"check-battle-field-grade-lead-the-ball;min:-128;max:127;default:0" json:"check-battle-field-grade-lead-the-ball" xml:"check-battle-field-grade-lead-the-ball,attr"`
	CheckClosetCollectingGrade           int16 `bns:"check-closet-collecting-grade;max:32767;default:0" json:"check-closet-collecting-grade" xml:"check-closet-collecting-grade,attr"`
	CheckContentQuota                    string `bns:"check-content-quota;max:0" json:"check-content-quota" xml:"check-content-quota,attr"`
	CheckSoulBoostSeasonBm               int32 `bns:"check-soul-boost-season-bm;min:-2147483647;default:0" json:"check-soul-boost-season-bm" xml:"check-soul-boost-season-bm,attr"`
	RequiredLevel                        int8 `bns:"required-level;max:100;default:1" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel                 int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredAccountLevel                 int16 `bns:"required-account-level;max:32767;default:0" json:"required-account-level" xml:"required-account-level,attr"`
	StartTime                            string `bns:"start-time;max:0" json:"start-time" xml:"start-time,attr"`
	EndTime                              string `bns:"end-time;max:0" json:"end-time" xml:"end-time,attr"`
	ItemSlotDisplayType                  ItemBuyPriceItemSlotDisplayType `bns:"item-slot-display-type;max:0;default:none" json:"item-slot-display-type" xml:"item-slot-display-type,attr"`
}

// 指定表名
func (ItemBuyPrice) TableName() string {
	return "ItemBuyPriceData.xml"
}

// 指定版本
func (ItemBuyPrice) TableVersion() string {
	return "6.0"
}


// ItemBuyPricePublisher 枚举类型定义
type ItemBuyPricePublisher string

const (
	ItemBuyPricePublisher_NONE ItemBuyPricePublisher = "NONE"
	ItemBuyPricePublisher_NCK ItemBuyPricePublisher = "NCK"
	ItemBuyPricePublisher_NCA ItemBuyPricePublisher = "NCA"
	ItemBuyPricePublisher_NCJ ItemBuyPricePublisher = "NCJ"
	ItemBuyPricePublisher_NCT ItemBuyPricePublisher = "NCT"
	ItemBuyPricePublisher_INV ItemBuyPricePublisher = "INV"
	ItemBuyPricePublisher_TX ItemBuyPricePublisher = "TX"
	ItemBuyPricePublisher_NCK_NEO_GOLD ItemBuyPricePublisher = "NCK_NEO_GOLD"
)

func (t *ItemBuyPricePublisher) UnmarshalText(text []byte) error {
	*t = ItemBuyPricePublisher(string(text))
	return nil
}


// ItemBuyPriceRequiredItembrandConditionType 枚举类型定义
type ItemBuyPriceRequiredItembrandConditionType string

const (
	ItemBuyPriceRequiredItembrandConditionType_NONE ItemBuyPriceRequiredItembrandConditionType = "none"
	ItemBuyPriceRequiredItembrandConditionType_ALL ItemBuyPriceRequiredItembrandConditionType = "all"
	ItemBuyPriceRequiredItembrandConditionType_WEAPON ItemBuyPriceRequiredItembrandConditionType = "weapon"
	ItemBuyPriceRequiredItembrandConditionType_SWORD ItemBuyPriceRequiredItembrandConditionType = "sword"
	ItemBuyPriceRequiredItembrandConditionType_BLADE_MASTER_SWORD ItemBuyPriceRequiredItembrandConditionType = "blade-master-sword"
	ItemBuyPriceRequiredItembrandConditionType_LYN_SWORD ItemBuyPriceRequiredItembrandConditionType = "lyn-sword"
	ItemBuyPriceRequiredItembrandConditionType_GAUNTLET ItemBuyPriceRequiredItembrandConditionType = "gauntlet"
	ItemBuyPriceRequiredItembrandConditionType_STAFF ItemBuyPriceRequiredItembrandConditionType = "staff"
	ItemBuyPriceRequiredItembrandConditionType_AURA_BANGLE ItemBuyPriceRequiredItembrandConditionType = "aura-bangle"
	ItemBuyPriceRequiredItembrandConditionType_DAGGER ItemBuyPriceRequiredItembrandConditionType = "dagger"
	ItemBuyPriceRequiredItembrandConditionType_AXE ItemBuyPriceRequiredItembrandConditionType = "axe"
	ItemBuyPriceRequiredItembrandConditionType_ACCESSORY ItemBuyPriceRequiredItembrandConditionType = "accessory"
	ItemBuyPriceRequiredItembrandConditionType_RING ItemBuyPriceRequiredItembrandConditionType = "ring"
	ItemBuyPriceRequiredItembrandConditionType_EARRING ItemBuyPriceRequiredItembrandConditionType = "earring"
	ItemBuyPriceRequiredItembrandConditionType_NECKLACE ItemBuyPriceRequiredItembrandConditionType = "necklace"
	ItemBuyPriceRequiredItembrandConditionType_BELT ItemBuyPriceRequiredItembrandConditionType = "belt"
	ItemBuyPriceRequiredItembrandConditionType_BRACELET ItemBuyPriceRequiredItembrandConditionType = "bracelet"
	ItemBuyPriceRequiredItembrandConditionType_SOUL ItemBuyPriceRequiredItembrandConditionType = "soul"
	ItemBuyPriceRequiredItembrandConditionType_ASSASSIN_DAGGER ItemBuyPriceRequiredItembrandConditionType = "assassin-dagger"
	ItemBuyPriceRequiredItembrandConditionType_WARLOCK_DAGGER ItemBuyPriceRequiredItembrandConditionType = "warlock-dagger"
	ItemBuyPriceRequiredItembrandConditionType_GEM_1 ItemBuyPriceRequiredItembrandConditionType = "gem-1"
	ItemBuyPriceRequiredItembrandConditionType_GEM_2 ItemBuyPriceRequiredItembrandConditionType = "gem-2"
	ItemBuyPriceRequiredItembrandConditionType_GEM_3 ItemBuyPriceRequiredItembrandConditionType = "gem-3"
	ItemBuyPriceRequiredItembrandConditionType_GEM_4 ItemBuyPriceRequiredItembrandConditionType = "gem-4"
	ItemBuyPriceRequiredItembrandConditionType_GEM_5 ItemBuyPriceRequiredItembrandConditionType = "gem-5"
	ItemBuyPriceRequiredItembrandConditionType_GEM_6 ItemBuyPriceRequiredItembrandConditionType = "gem-6"
	ItemBuyPriceRequiredItembrandConditionType_GEM_7 ItemBuyPriceRequiredItembrandConditionType = "gem-7"
	ItemBuyPriceRequiredItembrandConditionType_GEM_8 ItemBuyPriceRequiredItembrandConditionType = "gem-8"
	ItemBuyPriceRequiredItembrandConditionType_SOUL_2 ItemBuyPriceRequiredItembrandConditionType = "soul-2"
	ItemBuyPriceRequiredItembrandConditionType_GLOVES ItemBuyPriceRequiredItembrandConditionType = "gloves"
	ItemBuyPriceRequiredItembrandConditionType_PET_1 ItemBuyPriceRequiredItembrandConditionType = "pet-1"
	ItemBuyPriceRequiredItembrandConditionType_PET_2 ItemBuyPriceRequiredItembrandConditionType = "pet-2"
	ItemBuyPriceRequiredItembrandConditionType_KUNG_FU_FIGHTER_GAUNTLET ItemBuyPriceRequiredItembrandConditionType = "kung-fu-fighter-gauntlet"
	ItemBuyPriceRequiredItembrandConditionType_SOUL_FIGHTER_GAUNTLET ItemBuyPriceRequiredItembrandConditionType = "soul-fighter-gauntlet"
	ItemBuyPriceRequiredItembrandConditionType_SHOOTER_GUN ItemBuyPriceRequiredItembrandConditionType = "shooter-gun"
	ItemBuyPriceRequiredItembrandConditionType_RUNE_1 ItemBuyPriceRequiredItembrandConditionType = "rune-1"
	ItemBuyPriceRequiredItembrandConditionType_RUNE_2 ItemBuyPriceRequiredItembrandConditionType = "rune-2"
	ItemBuyPriceRequiredItembrandConditionType_WEAPON_ENCHANT_GEM ItemBuyPriceRequiredItembrandConditionType = "weapon-enchant-gem"
	ItemBuyPriceRequiredItembrandConditionType_WEAPON_ENCHANT_GEM_1 ItemBuyPriceRequiredItembrandConditionType = "weapon-enchant-gem-1"
	ItemBuyPriceRequiredItembrandConditionType_WEAPON_ENCHANT_GEM_2 ItemBuyPriceRequiredItembrandConditionType = "weapon-enchant-gem-2"
	ItemBuyPriceRequiredItembrandConditionType_GREAT_SWORD ItemBuyPriceRequiredItembrandConditionType = "great-sword"
	ItemBuyPriceRequiredItembrandConditionType_LONG_BOW ItemBuyPriceRequiredItembrandConditionType = "long-bow"
	ItemBuyPriceRequiredItembrandConditionType_SPEAR ItemBuyPriceRequiredItembrandConditionType = "spear"
	ItemBuyPriceRequiredItembrandConditionType_ORB ItemBuyPriceRequiredItembrandConditionType = "orb"
	ItemBuyPriceRequiredItembrandConditionType_DUAL_BLADE ItemBuyPriceRequiredItembrandConditionType = "dual-blade"
	ItemBuyPriceRequiredItembrandConditionType_NOVA ItemBuyPriceRequiredItembrandConditionType = "nova"
	ItemBuyPriceRequiredItembrandConditionType_BADGE_1 ItemBuyPriceRequiredItembrandConditionType = "badge-1"
	ItemBuyPriceRequiredItembrandConditionType_BADGE_2 ItemBuyPriceRequiredItembrandConditionType = "badge-2"
	ItemBuyPriceRequiredItembrandConditionType_BADGE_3 ItemBuyPriceRequiredItembrandConditionType = "badge-3"
	ItemBuyPriceRequiredItembrandConditionType_BADGE_APPEARANCE ItemBuyPriceRequiredItembrandConditionType = "badge-appearance"
	ItemBuyPriceRequiredItembrandConditionType_ACCESSORY_ENCHANT_GEM ItemBuyPriceRequiredItembrandConditionType = "accessory-enchant-gem"
	ItemBuyPriceRequiredItembrandConditionType_RING_ENCHANT_GEM_1 ItemBuyPriceRequiredItembrandConditionType = "ring-enchant-gem-1"
	ItemBuyPriceRequiredItembrandConditionType_RING_ENCHANT_GEM_2 ItemBuyPriceRequiredItembrandConditionType = "ring-enchant-gem-2"
	ItemBuyPriceRequiredItembrandConditionType_RING_ENCHANT_GEM_3 ItemBuyPriceRequiredItembrandConditionType = "ring-enchant-gem-3"
	ItemBuyPriceRequiredItembrandConditionType_EARRING_ENCHANT_GEM_1 ItemBuyPriceRequiredItembrandConditionType = "earring-enchant-gem-1"
	ItemBuyPriceRequiredItembrandConditionType_EARRING_ENCHANT_GEM_2 ItemBuyPriceRequiredItembrandConditionType = "earring-enchant-gem-2"
	ItemBuyPriceRequiredItembrandConditionType_EARRING_ENCHANT_GEM_3 ItemBuyPriceRequiredItembrandConditionType = "earring-enchant-gem-3"
	ItemBuyPriceRequiredItembrandConditionType_NECKLACE_ENCHANT_GEM_1 ItemBuyPriceRequiredItembrandConditionType = "necklace-enchant-gem-1"
	ItemBuyPriceRequiredItembrandConditionType_NECKLACE_ENCHANT_GEM_2 ItemBuyPriceRequiredItembrandConditionType = "necklace-enchant-gem-2"
	ItemBuyPriceRequiredItembrandConditionType_NECKLACE_ENCHANT_GEM_3 ItemBuyPriceRequiredItembrandConditionType = "necklace-enchant-gem-3"
	ItemBuyPriceRequiredItembrandConditionType_BELT_ENCHANT_GEM_1 ItemBuyPriceRequiredItembrandConditionType = "belt-enchant-gem-1"
	ItemBuyPriceRequiredItembrandConditionType_BELT_ENCHANT_GEM_2 ItemBuyPriceRequiredItembrandConditionType = "belt-enchant-gem-2"
	ItemBuyPriceRequiredItembrandConditionType_BELT_ENCHANT_GEM_3 ItemBuyPriceRequiredItembrandConditionType = "belt-enchant-gem-3"
	ItemBuyPriceRequiredItembrandConditionType_BRACELET_ENCHANT_GEM_1 ItemBuyPriceRequiredItembrandConditionType = "bracelet-enchant-gem-1"
	ItemBuyPriceRequiredItembrandConditionType_BRACELET_ENCHANT_GEM_2 ItemBuyPriceRequiredItembrandConditionType = "bracelet-enchant-gem-2"
	ItemBuyPriceRequiredItembrandConditionType_BRACELET_ENCHANT_GEM_3 ItemBuyPriceRequiredItembrandConditionType = "bracelet-enchant-gem-3"
	ItemBuyPriceRequiredItembrandConditionType_GLOVES_ENCHANT_GEM_1 ItemBuyPriceRequiredItembrandConditionType = "gloves-enchant-gem-1"
	ItemBuyPriceRequiredItembrandConditionType_GLOVES_ENCHANT_GEM_2 ItemBuyPriceRequiredItembrandConditionType = "gloves-enchant-gem-2"
	ItemBuyPriceRequiredItembrandConditionType_GLOVES_ENCHANT_GEM_3 ItemBuyPriceRequiredItembrandConditionType = "gloves-enchant-gem-3"
	ItemBuyPriceRequiredItembrandConditionType_INSTRUMENT ItemBuyPriceRequiredItembrandConditionType = "instrument"
	ItemBuyPriceRequiredItembrandConditionType_ARMLET_1 ItemBuyPriceRequiredItembrandConditionType = "armlet-1"
	ItemBuyPriceRequiredItembrandConditionType_ARMLET_2 ItemBuyPriceRequiredItembrandConditionType = "armlet-2"
)

func (t *ItemBuyPriceRequiredItembrandConditionType) UnmarshalText(text []byte) error {
	*t = ItemBuyPriceRequiredItembrandConditionType(string(text))
	return nil
}


// ItemBuyPriceItemSlotDisplayType 枚举类型定义
type ItemBuyPriceItemSlotDisplayType string

const (
	ItemBuyPriceItemSlotDisplayType_NONE ItemBuyPriceItemSlotDisplayType = "none"
	ItemBuyPriceItemSlotDisplayType_RECOMMANDED ItemBuyPriceItemSlotDisplayType = "recommanded"
	ItemBuyPriceItemSlotDisplayType_NEW ItemBuyPriceItemSlotDisplayType = "new"
)

func (t *ItemBuyPriceItemSlotDisplayType) UnmarshalText(text []byte) error {
	*t = ItemBuyPriceItemSlotDisplayType(string(text))
	return nil
}

