package game

import (
	"bnszs-data/models"
)

// Zonerule 模型
type Zonerule struct {
	models.Record
	Zone                                           int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	EnableInfiniteHyperEnergy                      bool `bns:"enable-infinite-hyper-energy;max:0;default:n" json:"enable-infinite-hyper-energy" xml:"enable-infinite-hyper-energy,attr"`
	EnableResetCombatMode                          bool `bns:"enable-reset-combat-mode;max:0;default:n" json:"enable-reset-combat-mode" xml:"enable-reset-combat-mode,attr"`
	ResetCombatModeRecycleDuration                 string `bns:"reset-combat-mode-recycle-duration;max:600000;default:0" json:"reset-combat-mode-recycle-duration" xml:"reset-combat-mode-recycle-duration,attr"`
	EnableCoOwnershipPouch                         bool `bns:"enable-co-ownership-pouch;max:0;default:n" json:"enable-co-ownership-pouch" xml:"enable-co-ownership-pouch,attr"`
	EnablePvp                                      bool `bns:"enable-pvp;max:0;default:n" json:"enable-pvp" xml:"enable-pvp,attr"`
	PvpModeType                                    ZonerulePvpModeType `bns:"pvp-mode-type;max:0;default:none" json:"pvp-mode-type" xml:"pvp-mode-type,attr"`
	RequiredInactivatedMainFaction                 bool `bns:"required_inactivated_main_faction;max:0;default:n" json:"required_inactivated_main_faction" xml:"required_inactivated_main_faction,attr"`
	RequiredActivatedMainFaction                   bool `bns:"required-activated-main-faction;max:0;default:n" json:"required-activated-main-faction" xml:"required-activated-main-faction,attr"`
	ApplyContentBanId                              ZoneruleApplyContentBanId `bns:"apply-content-ban-id;max:0;default:invalid" json:"apply-content-ban-id" xml:"apply-content-ban-id,attr"`
	AllowInvitePartyInArena                        bool `bns:"allow-invite-party-in-arena;max:0;default:n" json:"allow-invite-party-in-arena" xml:"allow-invite-party-in-arena,attr"`
	ShowLeaveZonePopupWhenNoPartyInArenaEnterance  bool `bns:"show-leave-zone-popup-when-no-party-in-arena-enterance;max:0;default:y" json:"show-leave-zone-popup-when-no-party-in-arena-enterance" xml:"show-leave-zone-popup-when-no-party-in-arena-enterance,attr"`
	RequiredAvailableWeeklyTime                    string `bns:"required-available-weekly-time;max:0" json:"required-available-weekly-time" xml:"required-available-weekly-time,attr"`
	Town                                           bool `bns:"town;max:0;default:n" json:"town" xml:"town,attr"`
	ReentrancePcspawnCheckLaterWhenEnterworld      bool `bns:"reentrance-pcspawn-check-later-when-enterworld;max:0;default:n" json:"reentrance-pcspawn-check-later-when-enterworld" xml:"reentrance-pcspawn-check-later-when-enterworld,attr"`
	InfiniteDurability                             bool `bns:"infinite-durability;max:0;default:n" json:"infinite-durability" xml:"infinite-durability,attr"`
	EnableAutoMode                                 bool `bns:"enable-auto-mode;max:0;default:n" json:"enable-auto-mode" xml:"enable-auto-mode,attr"`
	AutoModeType                                   ZoneruleAutoModeType `bns:"auto-mode-type;max:0;default:basic" json:"auto-mode-type" xml:"auto-mode-type,attr"`
	EnableAutoItemSupport                          bool `bns:"enable-auto-item-support;max:0;default:y" json:"enable-auto-item-support" xml:"enable-auto-item-support,attr"`
	ActivateVehicle                                bool `bns:"activate-vehicle;max:0;default:n" json:"activate-vehicle" xml:"activate-vehicle,attr"`
	EnableChangeChannel                            bool `bns:"enable-change-channel;max:0;default:y" json:"enable-change-channel" xml:"enable-change-channel,attr"`
	AllowInvitePartyInSameChannelOnly              bool `bns:"allow-invite-party-in-same-channel-only;max:0;default:n" json:"allow-invite-party-in-same-channel-only" xml:"allow-invite-party-in-same-channel-only,attr"`
	EnablePerformanceOption                        bool `bns:"enable-performance-option;max:0;default:n" json:"enable-performance-option" xml:"enable-performance-option,attr"`
	IsWorldBossSpawnZone                           bool `bns:"is-world-boss-spawn-zone;max:0;default:n" json:"is-world-boss-spawn-zone" xml:"is-world-boss-spawn-zone,attr"`
	UseDefaultSkill                                bool `bns:"use-default-skill;max:0;default:n" json:"use-default-skill" xml:"use-default-skill,attr"`
	ApplyMembershipBenefit                         bool `bns:"apply-membership-benefit;max:0;default:n" json:"apply-membership-benefit" xml:"apply-membership-benefit,attr"`
}

// 指定表名
func (Zonerule) TableName() string {
	return "ZoneruleData.xml"
}

// 指定版本
func (Zonerule) TableVersion() string {
	return "10.1"
}


// ZonerulePvpModeType 枚举类型定义
type ZonerulePvpModeType string

const (
	ZonerulePvpModeType_NONE ZonerulePvpModeType = "none"
	ZonerulePvpModeType_FREE_FOR_ALL ZonerulePvpModeType = "free-for-all"
)

func (t *ZonerulePvpModeType) UnmarshalText(text []byte) error {
	*t = ZonerulePvpModeType(string(text))
	return nil
}


// ZoneruleApplyContentBanId 枚举类型定义
type ZoneruleApplyContentBanId string

const (
	ZoneruleApplyContentBanId_INVALID ZoneruleApplyContentBanId = "invalid"
	ZoneruleApplyContentBanId_DUEL ZoneruleApplyContentBanId = "duel"
	ZoneruleApplyContentBanId_FACTION_BATTLE_FIELD ZoneruleApplyContentBanId = "faction battle field"
	ZoneruleApplyContentBanId_DUNGEON ZoneruleApplyContentBanId = "dungeon"
	ZoneruleApplyContentBanId_ATTENDANCE ZoneruleApplyContentBanId = "attendance"
	ZoneruleApplyContentBanId_JUMPING_CHARACTER ZoneruleApplyContentBanId = "jumping character"
	ZoneruleApplyContentBanId_DUEL_BOT_CHALLENGE ZoneruleApplyContentBanId = "duel bot challenge"
	ZoneruleApplyContentBanId_FRAUD ZoneruleApplyContentBanId = "fraud"
	ZoneruleApplyContentBanId_ZONE_RULE_GROUP ZoneruleApplyContentBanId = "zone rule group"
	ZoneruleApplyContentBanId_PARTY_BATTLE_FIELD_MATCHING ZoneruleApplyContentBanId = "party battle field matching"
	ZoneruleApplyContentBanId_DUEL_MATCHING ZoneruleApplyContentBanId = "duel matching"
)

func (t *ZoneruleApplyContentBanId) UnmarshalText(text []byte) error {
	*t = ZoneruleApplyContentBanId(string(text))
	return nil
}


// ZoneruleAutoModeType 枚举类型定义
type ZoneruleAutoModeType string

const (
	ZoneruleAutoModeType_DISALLOW ZoneruleAutoModeType = "disallow"
	ZoneruleAutoModeType_BASIC ZoneruleAutoModeType = "basic"
	ZoneruleAutoModeType_ADVANCED ZoneruleAutoModeType = "advanced"
)

func (t *ZoneruleAutoModeType) UnmarshalText(text []byte) error {
	*t = ZoneruleAutoModeType(string(text))
	return nil
}

