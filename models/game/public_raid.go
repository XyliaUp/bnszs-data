package game

import (
	"bnszs-data/models"
)

// PublicRaid 模型
type PublicRaid struct {
	models.Record
	Alias                           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                            string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Id                              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	MaxPcCount                      int8 `bns:"max-pc-count;required:true;min:6;max:100" json:"max-pc-count" xml:"max-pc-count,attr"`
	MaxPartyCount                   int8 `bns:"max-party-count;min:2;max:30;default:2" json:"max-party-count" xml:"max-party-count,attr"`
	RoundId                         int8 `bns:"round-id;required:true;max:5" json:"round-id" xml:"round-id,attr"`
	RequiredLevel                   int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel            int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest          []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck     PublicRaidRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	RequiredAvailableWeeklyTime     string `bns:"required-available-weekly-time;max:0" json:"required-available-weekly-time" xml:"required-available-weekly-time,attr"`
	StartWeeklyTime                 string `bns:"start-weekly-time;max:0" json:"start-weekly-time" xml:"start-weekly-time,attr"`
	StandByDurationSecond           int16 `bns:"stand-by-duration-second;min:-32768;max:32767;default:0" json:"stand-by-duration-second" xml:"stand-by-duration-second,attr"`
	Group                           string `bns:"group;max:0" json:"group" xml:"group,attr"`
	ArenaEntranceZone               string `bns:"arena-entrance-zone;max:0" json:"arena-entrance-zone" xml:"arena-entrance-zone,attr"`
	EnterPcSpawn                    string `bns:"enter-pc-spawn;required:true;max:0" json:"enter-pc-spawn" xml:"enter-pc-spawn,attr"`
	PublicraidName2                 string `bns:"publicraid-name2;max:0" json:"publicraid-name2" xml:"publicraid-name2,attr"`
	PublicraidDesc                  string `bns:"publicraid-desc;max:0" json:"publicraid-desc" xml:"publicraid-desc,attr"`
	RewardSummary                   string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	PublicraidIcon                  string `bns:"publicraid-icon;max:256" json:"publicraid-icon" xml:"publicraid-icon,attr"`
	PublicraidImage                 string `bns:"publicraid-image;max:256" json:"publicraid-image" xml:"publicraid-image,attr"`
	EnableResetCombatMode           bool `bns:"enable-reset-combat-mode;max:0;default:n" json:"enable-reset-combat-mode" xml:"enable-reset-combat-mode,attr"`
	ResetCombatModeRecycleDuration  string `bns:"reset-combat-mode-recycle-duration;max:600000;default:0" json:"reset-combat-mode-recycle-duration" xml:"reset-combat-mode-recycle-duration,attr"`
	PublicRaidKismetName            []string `bns:"public-raid-kismet-name;repeat:30;max:100" json:"public-raid-kismet-name" xml:"public-raid-kismet-name,attr"`
	PublicRaidNpcForKismet          []string `bns:"public-raid-npc-for-kismet;repeat:30;max:0" json:"public-raid-npc-for-kismet" xml:"public-raid-npc-for-kismet,attr"`
	EnableCustomPouchDropPosition   bool `bns:"enable-custom-pouch-drop-position;max:0;default:n" json:"enable-custom-pouch-drop-position" xml:"enable-custom-pouch-drop-position,attr"`
	PouchPosX                       float32 `bns:"pouch-pos-x;max:0;default:0" json:"pouch-pos-x" xml:"pouch-pos-x,attr"`
	PouchPosY                       float32 `bns:"pouch-pos-y;max:0;default:0" json:"pouch-pos-y" xml:"pouch-pos-y,attr"`
	PouchPosZ                       float32 `bns:"pouch-pos-z;max:0;default:0" json:"pouch-pos-z" xml:"pouch-pos-z,attr"`
	EndByDurationSecond             int16 `bns:"end-by-duration-second;min:-32768;max:32767;default:0" json:"end-by-duration-second" xml:"end-by-duration-second,attr"`
	ExitEnvName                     string `bns:"exit-env-name;max:100" json:"exit-env-name" xml:"exit-env-name,attr"`
	BossNpcAlias                    []string `bns:"boss-npc-alias;repeat:8;max:0" json:"boss-npc-alias" xml:"boss-npc-alias,attr"`
	BossNpcSection                  []string `bns:"boss-npc-section;repeat:8;max:0" json:"boss-npc-section" xml:"boss-npc-section,attr"`
	PublicRaidPublicRaid1           PublicRaidPublicRaid1 `bns:"public-raid-1" json:"public-raid-1" xml:"public-raid-1"`
	PublicRaidPublicRaid2           PublicRaidPublicRaid2 `bns:"public-raid-2" json:"public-raid-2" xml:"public-raid-2"`
	PublicRaidPublicRaid3           PublicRaidPublicRaid3 `bns:"public-raid-3" json:"public-raid-3" xml:"public-raid-3"`
	PublicRaidPublicRaid4           PublicRaidPublicRaid4 `bns:"public-raid-4" json:"public-raid-4" xml:"public-raid-4"`
	PublicRaidPublicRaid5           PublicRaidPublicRaid5 `bns:"public-raid-5" json:"public-raid-5" xml:"public-raid-5"`
	PublicRaidInterBattleField      PublicRaidInterBattleField `bns:"inter-battle-field" json:"inter-battle-field" xml:"inter-battle-field"`
	PublicRaidGuerrillaEvent        PublicRaidGuerrillaEvent `bns:"guerrilla-event" json:"guerrilla-event" xml:"guerrilla-event"`
}

// 指定表名
func (PublicRaid) TableName() string {
	return "PublicRaidData.xml"
}

// 指定版本
func (PublicRaid) TableVersion() string {
	return "5.4"
}


// PublicRaidRequiredPrecedingQuestCheck 枚举类型定义
type PublicRaidRequiredPrecedingQuestCheck string

const (
	PublicRaidRequiredPrecedingQuestCheck_AND PublicRaidRequiredPrecedingQuestCheck = "and"
	PublicRaidRequiredPrecedingQuestCheck_OR PublicRaidRequiredPrecedingQuestCheck = "or"
)

func (t *PublicRaidRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = PublicRaidRequiredPrecedingQuestCheck(string(text))
	return nil
}


// PublicRaidPublicRaid1 子结构
type PublicRaidPublicRaid1 struct {
	EnablePublicRaidEvent  bool `bns:"enable-public-raid-event;max:0;default:n" json:"enable-public-raid-event" xml:"enable-public-raid-event,attr"`
}

// PublicRaidPublicRaid2 子结构
type PublicRaidPublicRaid2 struct {
}

// PublicRaidPublicRaid3 子结构
type PublicRaidPublicRaid3 struct {
	EnableTimeLimitFieldZone  bool `bns:"enable-time-limit-field-zone;max:0;default:n" json:"enable-time-limit-field-zone" xml:"enable-time-limit-field-zone,attr"`
}

// PublicRaidPublicRaid4 子结构
type PublicRaidPublicRaid4 struct {
	RaidDungeon  string `bns:"raid-dungeon;max:0" json:"raid-dungeon" xml:"raid-dungeon,attr"`
}

// PublicRaidPublicRaid5 子结构
type PublicRaidPublicRaid5 struct {
}

// PublicRaidInterBattleField 子结构
type PublicRaidInterBattleField struct {
	PortalTicketItemInfo          string `bns:"portal-ticket-item-info;max:0" json:"portal-ticket-item-info" xml:"portal-ticket-item-info,attr"`
	EntranceQuota                 string `bns:"entrance-quota;max:0" json:"entrance-quota" xml:"entrance-quota,attr"`
	ArenaPortal                   string `bns:"arena-portal;max:0" json:"arena-portal" xml:"arena-portal,attr"`
	ArenaMoveMaxPartyMemberCount  int8 `bns:"arena-move-max-party-member-count;min:1;max:6;default:1" json:"arena-move-max-party-member-count" xml:"arena-move-max-party-member-count,attr"`
}

// PublicRaidGuerrillaEvent 子结构
type PublicRaidGuerrillaEvent struct {
	SystemMenuIcon           string `bns:"system-menu-icon;max:256" json:"system-menu-icon" xml:"system-menu-icon,attr"`
	HudNotificationMenuName  string `bns:"hud-notification-menu-name;max:0" json:"hud-notification-menu-name" xml:"hud-notification-menu-name,attr"`
	ArenaPortal              string `bns:"arena-portal;max:0" json:"arena-portal" xml:"arena-portal,attr"`
}
