package game

import (
	"bnszs-data/models"
)

// Zonetriggereventstage 模型
type Zonetriggereventstage struct {
	models.Record
	Zone                                                       int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	ZoneModeSetId                                              int8 `bns:"zone-mode-set-id;key:true;required:true;min:1;max:1" json:"zone-mode-set-id" xml:"zone-mode-set-id,attr"`
	ZoneMode                                                   int8 `bns:"zone-mode;key:true;required:true;max:4" json:"zone-mode" xml:"zone-mode,attr"`
	BranchId                                                   int8 `bns:"branch-id;key:true;required:true;min:1;max:2" json:"branch-id" xml:"branch-id,attr"`
	Alias                                                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	NextCond                                                   []string `bns:"next-cond;repeat:7;max:0" json:"next-cond" xml:"next-cond,attr"`
	NextCondBranchId                                           []int8 `bns:"next-cond-branch-id;repeat:7;min:1;max:2;default:1" json:"next-cond-branch-id" xml:"next-cond-branch-id,attr"`
	BroadcastContext                                           ZonetriggereventstageBroadcastContext `bns:"broadcast-context;max:0;default:none" json:"broadcast-context" xml:"broadcast-context,attr"`
	StartStageKismet                                           string `bns:"start-stage-kismet;max:50" json:"start-stage-kismet" xml:"start-stage-kismet,attr"`
	EndStageKismet                                             string `bns:"end-stage-kismet;max:50" json:"end-stage-kismet" xml:"end-stage-kismet,attr"`
	ZonetriggereventstageStageStandByClassicField              ZonetriggereventstageStageStandByClassicField `bns:"stage-stand-by-classic-field" json:"stage-stand-by-classic-field" xml:"stage-stand-by-classic-field"`
	ZonetriggereventstageStageStandByGuildBattleFieldEntrance  ZonetriggereventstageStageStandByGuildBattleFieldEntrance `bns:"stage-stand-by-guild-battle-field-entrance" json:"stage-stand-by-guild-battle-field-entrance" xml:"stage-stand-by-guild-battle-field-entrance"`
	ZonetriggereventstageStageStandByPersistantZone            ZonetriggereventstageStageStandByPersistantZone `bns:"stage-stand-by-persistant-zone" json:"stage-stand-by-persistant-zone" xml:"stage-stand-by-persistant-zone"`
	ZonetriggereventstageStageStandByInstantZone               ZonetriggereventstageStageStandByInstantZone `bns:"stage-stand-by-instant-zone" json:"stage-stand-by-instant-zone" xml:"stage-stand-by-instant-zone"`
	ZonetriggereventstageStage                                 ZonetriggereventstageStage `bns:"stage" json:"stage" xml:"stage"`
}

// 指定表名
func (Zonetriggereventstage) TableName() string {
	return "ZonetriggereventstageData.xml"
}

// 指定版本
func (Zonetriggereventstage) TableVersion() string {
	return "2.1"
}


// ZonetriggereventstageBroadcastContext 枚举类型定义
type ZonetriggereventstageBroadcastContext string

const (
	ZonetriggereventstageBroadcastContext_NONE ZonetriggereventstageBroadcastContext = "none"
	ZonetriggereventstageBroadcastContext_TIMEOUT_TIME ZonetriggereventstageBroadcastContext = "timeout-time"
	ZonetriggereventstageBroadcastContext_BOSS_CHALLENGE_ATTRACTION_ROUND ZonetriggereventstageBroadcastContext = "boss-challenge-attraction-round"
)

func (t *ZonetriggereventstageBroadcastContext) UnmarshalText(text []byte) error {
	*t = ZonetriggereventstageBroadcastContext(string(text))
	return nil
}


// ZonetriggereventstageStageStandByClassicField 子结构
type ZonetriggereventstageStageStandByClassicField struct {
}

// ZonetriggereventstageStageStandByGuildBattleFieldEntrance 子结构
type ZonetriggereventstageStageStandByGuildBattleFieldEntrance struct {
	MinGrowingChannel    int8 `bns:"min-growing-channel;max:4;default:0" json:"min-growing-channel" xml:"min-growing-channel,attr"`
	TotalDurationMinute  []int16 `bns:"total-duration-minute;repeat:7;max:1440;default:0" json:"total-duration-minute" xml:"total-duration-minute,attr"`
}

// ZonetriggereventstageStageStandByPersistantZone 子结构
type ZonetriggereventstageStageStandByPersistantZone struct {
	AllChannel                 bool `bns:"all-channel;max:0;default:n" json:"all-channel" xml:"all-channel,attr"`
	MaxChannel                 int8 `bns:"max-channel;max:5;default:0" json:"max-channel" xml:"max-channel,attr"`
	MaxEventChannel            int8 `bns:"max-event-channel;max:15;default:0" json:"max-event-channel" xml:"max-event-channel,attr"`
	MinGrowingChannel          int8 `bns:"min-growing-channel;max:4;default:0" json:"min-growing-channel" xml:"min-growing-channel,attr"`
	TotalDurationMinute        []int16 `bns:"total-duration-minute;repeat:7;max:1440;default:0" json:"total-duration-minute" xml:"total-duration-minute,attr"`
	PersistantZoneSubtype      ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype `bns:"persistant-zone-subtype;max:0;default:none" json:"persistant-zone-subtype" xml:"persistant-zone-subtype,attr"`
	EventChannelText           string `bns:"event-channel-text;max:0" json:"event-channel-text" xml:"event-channel-text,attr"`
	EventNotifyDiffZone        []string `bns:"event-notify-diff-zone;repeat:6;max:0" json:"event-notify-diff-zone" xml:"event-notify-diff-zone,attr"`
	EventNotifyDiffZoneMsg     string `bns:"event-notify-diff-zone-msg;max:0" json:"event-notify-diff-zone-msg" xml:"event-notify-diff-zone-msg,attr"`
	EventNotifyDiffChannelMsg  string `bns:"event-notify-diff-channel-msg;max:0" json:"event-notify-diff-channel-msg" xml:"event-notify-diff-channel-msg,attr"`
	EventNotifyMsg             string `bns:"event-notify-msg;max:0" json:"event-notify-msg" xml:"event-notify-msg,attr"`
}

// ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype 枚举类型定义
type ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype string

const (
	ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype_NONE ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype = "none"
	ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype_INVADE_TOWN ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype = "invade-town"
	ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype_FACTION_STAGE ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype = "faction-stage"
)

func (t *ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype) UnmarshalText(text []byte) error {
	*t = ZonetriggereventstageStageStandByPersistantZonePersistantZoneSubtype(string(text))
	return nil
}


// ZonetriggereventstageStageStandByInstantZone 子结构
type ZonetriggereventstageStageStandByInstantZone struct {
}

// ZonetriggereventstageStage 子结构
type ZonetriggereventstageStage struct {
	FailCond  []string `bns:"fail-cond;repeat:3;max:0" json:"fail-cond" xml:"fail-cond,attr"`
}
