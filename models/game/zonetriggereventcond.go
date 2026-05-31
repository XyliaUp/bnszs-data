package game

import (
	"bnszs-data/models"
)

// Zonetriggereventcond 模型
type Zonetriggereventcond struct {
	models.Record
	Alias                                                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	CondContentsType                                          ZonetriggereventcondCondContentsType `bns:"cond-contents-type;max:0;default:none" json:"cond-contents-type" xml:"cond-contents-type,attr"`
	CondEventMessage                                          string `bns:"cond-event-message;max:0" json:"cond-event-message" xml:"cond-event-message,attr"`
	ZonetriggereventcondWeeklyEvent                           ZonetriggereventcondWeeklyEvent `bns:"weekly-event" json:"weekly-event" xml:"weekly-event"`
	ZonetriggereventcondTimeoutEvent                          ZonetriggereventcondTimeoutEvent `bns:"timeout-event" json:"timeout-event" xml:"timeout-event"`
	ZonetriggereventcondNpcKilledEvent                        ZonetriggereventcondNpcKilledEvent `bns:"npc-killed-event" json:"npc-killed-event" xml:"npc-killed-event"`
	ZonetriggereventcondNpcKilledEvent2                       ZonetriggereventcondNpcKilledEvent2 `bns:"npc-killed-event2" json:"npc-killed-event2" xml:"npc-killed-event2"`
	ZonetriggereventcondNpcSurvivedScoreDecisionTimeoutEvent  ZonetriggereventcondNpcSurvivedScoreDecisionTimeoutEvent `bns:"npc-survived-score-decision-timeout-event" json:"npc-survived-score-decision-timeout-event" xml:"npc-survived-score-decision-timeout-event"`
	ZonetriggereventcondNpcSurvivedTimeoutEvent               ZonetriggereventcondNpcSurvivedTimeoutEvent `bns:"npc-survived-timeout-event" json:"npc-survived-timeout-event" xml:"npc-survived-timeout-event"`
	ZonetriggereventcondBossChallengeTimeoutEvent             ZonetriggereventcondBossChallengeTimeoutEvent `bns:"boss-challenge-timeout-event" json:"boss-challenge-timeout-event" xml:"boss-challenge-timeout-event"`
	ZonetriggereventcondBossChallengeRoundScoreEvent          ZonetriggereventcondBossChallengeRoundScoreEvent `bns:"boss-challenge-round-score-event" json:"boss-challenge-round-score-event" xml:"boss-challenge-round-score-event"`
	ZonetriggereventcondBossChallengeBossNpcKilledEvent       ZonetriggereventcondBossChallengeBossNpcKilledEvent `bns:"boss-challenge-boss-npc-killed-event" json:"boss-challenge-boss-npc-killed-event" xml:"boss-challenge-boss-npc-killed-event"`
	ZonetriggereventcondRandomTimeIntervalEvent               ZonetriggereventcondRandomTimeIntervalEvent `bns:"random-time-interval-event" json:"random-time-interval-event" xml:"random-time-interval-event"`
}

// 指定表名
func (Zonetriggereventcond) TableName() string {
	return "ZonetriggereventcondData.xml"
}

// 指定版本
func (Zonetriggereventcond) TableVersion() string {
	return "3.1"
}


// ZonetriggereventcondCondContentsType 枚举类型定义
type ZonetriggereventcondCondContentsType string

const (
	ZonetriggereventcondCondContentsType_NONE ZonetriggereventcondCondContentsType = "none"
	ZonetriggereventcondCondContentsType_FACTION_STAGE_FACTION_1_WIN ZonetriggereventcondCondContentsType = "faction-stage-faction-1-win"
	ZonetriggereventcondCondContentsType_FACTION_STAGE_FACTION_2_WIN ZonetriggereventcondCondContentsType = "faction-stage-faction-2-win"
)

func (t *ZonetriggereventcondCondContentsType) UnmarshalText(text []byte) error {
	*t = ZonetriggereventcondCondContentsType(string(text))
	return nil
}


// ZonetriggereventcondWeeklyEvent 子结构
type ZonetriggereventcondWeeklyEvent struct {
	EventDayOfWeek  ZonetriggereventcondWeeklyEventEventDayOfWeek `bns:"event-day-of-week;required:true;max:0" json:"event-day-of-week" xml:"event-day-of-week,attr"`
	EventHour       []int8 `bns:"event-hour;repeat:12;min:-1;max:23;default:-1" json:"event-hour" xml:"event-hour,attr"`
	EventMinute     []int8 `bns:"event-minute;repeat:12;min:-1;max:59;default:-1" json:"event-minute" xml:"event-minute,attr"`
}

// ZonetriggereventcondWeeklyEventEventDayOfWeek 枚举类型定义
type ZonetriggereventcondWeeklyEventEventDayOfWeek string

const (
	ZonetriggereventcondWeeklyEventEventDayOfWeek_SUN ZonetriggereventcondWeeklyEventEventDayOfWeek = "sun"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_MON ZonetriggereventcondWeeklyEventEventDayOfWeek = "mon"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_TUE ZonetriggereventcondWeeklyEventEventDayOfWeek = "tue"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_WED ZonetriggereventcondWeeklyEventEventDayOfWeek = "wed"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_THU ZonetriggereventcondWeeklyEventEventDayOfWeek = "thu"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_FRI ZonetriggereventcondWeeklyEventEventDayOfWeek = "fri"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_SAT ZonetriggereventcondWeeklyEventEventDayOfWeek = "sat"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_THU_FRI ZonetriggereventcondWeeklyEventEventDayOfWeek = "thu-fri"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_MON_TUE_WED_THU ZonetriggereventcondWeeklyEventEventDayOfWeek = "mon-tue-wed-thu"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_FRI_SAT_SUN ZonetriggereventcondWeeklyEventEventDayOfWeek = "fri-sat-sun"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_TUE_THU ZonetriggereventcondWeeklyEventEventDayOfWeek = "tue-thu"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_WEEKEND ZonetriggereventcondWeeklyEventEventDayOfWeek = "weekend"
	ZonetriggereventcondWeeklyEventEventDayOfWeek_ENTIRE_WEEK ZonetriggereventcondWeeklyEventEventDayOfWeek = "entire-week"
)

func (t *ZonetriggereventcondWeeklyEventEventDayOfWeek) UnmarshalText(text []byte) error {
	*t = ZonetriggereventcondWeeklyEventEventDayOfWeek(string(text))
	return nil
}


// ZonetriggereventcondTimeoutEvent 子结构
type ZonetriggereventcondTimeoutEvent struct {
}

// ZonetriggereventcondNpcKilledEvent 子结构
type ZonetriggereventcondNpcKilledEvent struct {
}

// ZonetriggereventcondNpcKilledEvent2 子结构
type ZonetriggereventcondNpcKilledEvent2 struct {
}

// ZonetriggereventcondNpcSurvivedScoreDecisionTimeoutEvent 子结构
type ZonetriggereventcondNpcSurvivedScoreDecisionTimeoutEvent struct {
}

// ZonetriggereventcondNpcSurvivedTimeoutEvent 子结构
type ZonetriggereventcondNpcSurvivedTimeoutEvent struct {
}

// ZonetriggereventcondBossChallengeTimeoutEvent 子结构
type ZonetriggereventcondBossChallengeTimeoutEvent struct {
}

// ZonetriggereventcondBossChallengeRoundScoreEvent 子结构
type ZonetriggereventcondBossChallengeRoundScoreEvent struct {
}

// ZonetriggereventcondBossChallengeBossNpcKilledEvent 子结构
type ZonetriggereventcondBossChallengeBossNpcKilledEvent struct {
}

// ZonetriggereventcondRandomTimeIntervalEvent 子结构
type ZonetriggereventcondRandomTimeIntervalEvent struct {
}
