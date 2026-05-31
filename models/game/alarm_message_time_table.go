package game

import (
	"bnszs-data/models"
)

// AlarmMessageTimeTable 模型
type AlarmMessageTimeTable struct {
	models.Record
	Alias                                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	WeeklyTimeTable                            string `bns:"weekly-time-table;max:0" json:"weekly-time-table" xml:"weekly-time-table,attr"`
	AlarmType                                  AlarmMessageTimeTableAlarmType `bns:"alarm-type;required:true;max:0" json:"alarm-type" xml:"alarm-type,attr"`
	StartGamemessage                           string `bns:"start-gamemessage;max:0" json:"start-gamemessage" xml:"start-gamemessage,attr"`
	StartGamemessageRemain                     string `bns:"start-gamemessage_remain;max:0" json:"start-gamemessage_remain" xml:"start-gamemessage_remain,attr"`
	EndGamemessage                             string `bns:"end-gamemessage;max:0" json:"end-gamemessage" xml:"end-gamemessage,attr"`
	EndGamemessageRemain                       string `bns:"end-gamemessage_remain;max:0" json:"end-gamemessage_remain" xml:"end-gamemessage_remain,attr"`
	ClockAlarmDescStart                        string `bns:"clock-alarm-desc-start;max:0" json:"clock-alarm-desc-start" xml:"clock-alarm-desc-start,attr"`
	ClockAlarmDescProgressing                  string `bns:"clock-alarm-desc-progressing;max:0" json:"clock-alarm-desc-progressing" xml:"clock-alarm-desc-progressing,attr"`
	ClockAlarmDescEnd                          string `bns:"clock-alarm-desc-end;max:0" json:"clock-alarm-desc-end" xml:"clock-alarm-desc-end,attr"`
	Name2                                      string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	HudIconTooltipDesc                         string `bns:"hud-icon-tooltip-desc;max:0" json:"hud-icon-tooltip-desc" xml:"hud-icon-tooltip-desc,attr"`
	HudIconNormal                              string `bns:"hud-icon-normal;max:256" json:"hud-icon-normal" xml:"hud-icon-normal,attr"`
	HudIconActivated                           string `bns:"hud-icon-activated;max:256" json:"hud-icon-activated" xml:"hud-icon-activated,attr"`
	AlarmMessageTimeTableNone                  AlarmMessageTimeTableNone `bns:"none" json:"none" xml:"none"`
	AlarmMessageTimeTableWorldBoss             AlarmMessageTimeTableWorldBoss `bns:"world-boss" json:"world-boss" xml:"world-boss"`
	AlarmMessageTimeTablePartyBattleFieldZone  AlarmMessageTimeTablePartyBattleFieldZone `bns:"party-battle-field-zone" json:"party-battle-field-zone" xml:"party-battle-field-zone"`
	AlarmMessageTimeTablePublicRaid            AlarmMessageTimeTablePublicRaid `bns:"public-raid" json:"public-raid" xml:"public-raid"`
}

// 指定表名
func (AlarmMessageTimeTable) TableName() string {
	return "AlarmMessageTimeTableData.xml"
}

// 指定版本
func (AlarmMessageTimeTable) TableVersion() string {
	return "2.3"
}


// AlarmMessageTimeTableAlarmType 枚举类型定义
type AlarmMessageTimeTableAlarmType string

const (
	AlarmMessageTimeTableAlarmType_NONE AlarmMessageTimeTableAlarmType = "none"
	AlarmMessageTimeTableAlarmType_BNS_TV_END AlarmMessageTimeTableAlarmType = "bns-tv-end"
	AlarmMessageTimeTableAlarmType_FEVERTIME_DUEL_END AlarmMessageTimeTableAlarmType = "fevertime-duel-end"
	AlarmMessageTimeTableAlarmType_FEVERTIME_PARTY_BATTLE_FIELD_END AlarmMessageTimeTableAlarmType = "fevertime-party_battle-field-end"
	AlarmMessageTimeTableAlarmType_FEVERTIME_TENDENCY_FIELD_END AlarmMessageTimeTableAlarmType = "fevertime-tendency-field-end"
	AlarmMessageTimeTableAlarmType_CHAMPIONSHIP_DUEL_END AlarmMessageTimeTableAlarmType = "championship-duel-end"
	AlarmMessageTimeTableAlarmType_GUILD_BATTLE_FIELD_END AlarmMessageTimeTableAlarmType = "guild-battle-field-end"
	AlarmMessageTimeTableAlarmType_GUILD_COMBAT_END AlarmMessageTimeTableAlarmType = "guild-combat-end"
	AlarmMessageTimeTableAlarmType_PEAKTIME_END AlarmMessageTimeTableAlarmType = "peaktime-end"
	AlarmMessageTimeTableAlarmType_INVADE_TOWN_END AlarmMessageTimeTableAlarmType = "invade-town-end"
	AlarmMessageTimeTableAlarmType_TRAINING_DUEL_END AlarmMessageTimeTableAlarmType = "training-duel-end"
	AlarmMessageTimeTableAlarmType_TRAINING_PARTY_BATTLE_FIELD_END AlarmMessageTimeTableAlarmType = "training-party-battle-field-end"
	AlarmMessageTimeTableAlarmType_FACTION_BATTLE_FIELD_END AlarmMessageTimeTableAlarmType = "faction-battle-field-end"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_ENTRANCE_END AlarmMessageTimeTableAlarmType = "public-raid-entrance-end"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_2_ENTRANCE_END AlarmMessageTimeTableAlarmType = "public-raid-2-entrance-end"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_3_ENTRANCE_END AlarmMessageTimeTableAlarmType = "public-raid-3-entrance-end"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_5_ENTRANCE_END AlarmMessageTimeTableAlarmType = "public-raid-5-entrance-end"
	AlarmMessageTimeTableAlarmType_TIMELIMIT_DUEL_SOLO_END AlarmMessageTimeTableAlarmType = "timelimit-duel-solo-end"
	AlarmMessageTimeTableAlarmType_TIMELIMIT_DUEL_TAGMATCH_END AlarmMessageTimeTableAlarmType = "timelimit-duel-tagmatch-end"
	AlarmMessageTimeTableAlarmType_BATTLEROYAL_ENTRANCE_END AlarmMessageTimeTableAlarmType = "battleroyal-entrance-end"
	AlarmMessageTimeTableAlarmType_BOARDGACHA_END AlarmMessageTimeTableAlarmType = "boardgacha-end"
	AlarmMessageTimeTableAlarmType_BNS_TV_START AlarmMessageTimeTableAlarmType = "bns-tv-start"
	AlarmMessageTimeTableAlarmType_FEVERTIME_DUEL_START AlarmMessageTimeTableAlarmType = "fevertime-duel-start"
	AlarmMessageTimeTableAlarmType_FEVERTIME_PARTY_BATTLE_FIELD_START AlarmMessageTimeTableAlarmType = "fevertime-party_battle-field-start"
	AlarmMessageTimeTableAlarmType_FEVERTIME_TENDENCY_FIELD_START AlarmMessageTimeTableAlarmType = "fevertime-tendency-field-start"
	AlarmMessageTimeTableAlarmType_CHAMPIONSHIP_DUEL_START AlarmMessageTimeTableAlarmType = "championship-duel-start"
	AlarmMessageTimeTableAlarmType_GUILD_BATTLE_FIELD_START AlarmMessageTimeTableAlarmType = "guild-battle-field-start"
	AlarmMessageTimeTableAlarmType_GUILD_COMBAT_START AlarmMessageTimeTableAlarmType = "guild-combat-start"
	AlarmMessageTimeTableAlarmType_PEAKTIME_START AlarmMessageTimeTableAlarmType = "peaktime-start"
	AlarmMessageTimeTableAlarmType_INVADE_TOWN_START AlarmMessageTimeTableAlarmType = "invade-town-start"
	AlarmMessageTimeTableAlarmType_TRAINING_DUEL_START AlarmMessageTimeTableAlarmType = "training-duel-start"
	AlarmMessageTimeTableAlarmType_TRAINING_PARTY_BATTLE_FIELD_START AlarmMessageTimeTableAlarmType = "training-party-battle-field-start"
	AlarmMessageTimeTableAlarmType_FACTION_BATTLE_FIELD_START AlarmMessageTimeTableAlarmType = "faction-battle-field-start"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_ENTRANCE_START AlarmMessageTimeTableAlarmType = "public-raid-entrance-start"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_2_ENTRANCE_START AlarmMessageTimeTableAlarmType = "public-raid-2-entrance-start"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_3_ENTRANCE_START AlarmMessageTimeTableAlarmType = "public-raid-3-entrance-start"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_5_ENTRANCE_START AlarmMessageTimeTableAlarmType = "public-raid-5-entrance-start"
	AlarmMessageTimeTableAlarmType_TIMELIMIT_DUEL_SOLO_START AlarmMessageTimeTableAlarmType = "timelimit-duel-solo-start"
	AlarmMessageTimeTableAlarmType_TIMELIMIT_DUEL_TAGMATCH_START AlarmMessageTimeTableAlarmType = "timelimit-duel-tagmatch-start"
	AlarmMessageTimeTableAlarmType_BATTLEROYAL_ENTRANCE_START AlarmMessageTimeTableAlarmType = "battleroyal-entrance-start"
	AlarmMessageTimeTableAlarmType_BOARDGACHA_START AlarmMessageTimeTableAlarmType = "boardgacha-start"
	AlarmMessageTimeTableAlarmType_ATTENDANCE_PLAYABLE AlarmMessageTimeTableAlarmType = "attendance-playable"
	AlarmMessageTimeTableAlarmType_ATTENDANCE_RESET AlarmMessageTimeTableAlarmType = "attendance-reset"
	AlarmMessageTimeTableAlarmType_RANDOM_STORE_RESET AlarmMessageTimeTableAlarmType = "random-store-reset"
	AlarmMessageTimeTableAlarmType_DAILY_QUEST_RESET AlarmMessageTimeTableAlarmType = "daily-quest-reset"
	AlarmMessageTimeTableAlarmType_WEEKLY_QUEST_RESET AlarmMessageTimeTableAlarmType = "weekly-quest-reset"
	AlarmMessageTimeTableAlarmType_DAILY_DUNGEON_RESET AlarmMessageTimeTableAlarmType = "daily-dungeon-reset"
	AlarmMessageTimeTableAlarmType_RAID_DUNGEON_RESET AlarmMessageTimeTableAlarmType = "raid-dungeon-reset"
	AlarmMessageTimeTableAlarmType_GOODS_STORE_TODAY_GOODS_RESET AlarmMessageTimeTableAlarmType = "goods-store-today-goods-reset"
	AlarmMessageTimeTableAlarmType_ATTENDANCE_TIME_TABLE_RESET AlarmMessageTimeTableAlarmType = "attendance-time-table-reset"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_ENTRANCE_NOTIFY AlarmMessageTimeTableAlarmType = "public-raid-entrance-notify"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_2_ENTRANCE_NOTIFY AlarmMessageTimeTableAlarmType = "public-raid-2-entrance-notify"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_3_ENTRANCE_NOTIFY AlarmMessageTimeTableAlarmType = "public-raid-3-entrance-notify"
	AlarmMessageTimeTableAlarmType_PUBLIC_RAID_5_ENTRANCE_NOTIFY AlarmMessageTimeTableAlarmType = "public-raid-5-entrance-notify"
	AlarmMessageTimeTableAlarmType_BATTLEROYAL_ENTRANCE_NOTIFY AlarmMessageTimeTableAlarmType = "battleroyal-entrance-notify"
	AlarmMessageTimeTableAlarmType_LIFE_CONTENTS_TIME_TABLE_RESET AlarmMessageTimeTableAlarmType = "life-contents-time-table-reset"
	AlarmMessageTimeTableAlarmType_ENERGY_POINT_REWARD_RESET AlarmMessageTimeTableAlarmType = "energy-point-reward-reset"
	AlarmMessageTimeTableAlarmType_DUNGEON_BONUS_REWARD_RESET AlarmMessageTimeTableAlarmType = "dungeon-bonus-reward-reset"
	AlarmMessageTimeTableAlarmType_START_NEW_TYPE AlarmMessageTimeTableAlarmType = "start-new-type"
	AlarmMessageTimeTableAlarmType_WORLDBOSS AlarmMessageTimeTableAlarmType = "worldboss"
	AlarmMessageTimeTableAlarmType_ALARM_MESSAGE_TIME_TABLE AlarmMessageTimeTableAlarmType = "alarm-message-time-table"
)

func (t *AlarmMessageTimeTableAlarmType) UnmarshalText(text []byte) error {
	*t = AlarmMessageTimeTableAlarmType(string(text))
	return nil
}


// AlarmMessageTimeTableNone 子结构
type AlarmMessageTimeTableNone struct {
}

// AlarmMessageTimeTableWorldBoss 子结构
type AlarmMessageTimeTableWorldBoss struct {
	WorldBossSpawnGroup  string `bns:"world-boss-spawn-group;max:0" json:"world-boss-spawn-group" xml:"world-boss-spawn-group,attr"`
}

// AlarmMessageTimeTablePartyBattleFieldZone 子结构
type AlarmMessageTimeTablePartyBattleFieldZone struct {
	PartyBattleFieldZone  string `bns:"party-battle-field-zone;max:0" json:"party-battle-field-zone" xml:"party-battle-field-zone,attr"`
}

// AlarmMessageTimeTablePublicRaid 子结构
type AlarmMessageTimeTablePublicRaid struct {
	PublicRaid  string `bns:"public-raid;max:0" json:"public-raid" xml:"public-raid,attr"`
}
