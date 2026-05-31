package game

import (
	"bnszs-data/models"
)

// TendencyField 模型
type TendencyField struct {
	models.Record
	Id                                     int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MainZone                               string `bns:"main-zone;required:true;max:0" json:"main-zone" xml:"main-zone,attr"`
	SubZone                                []string `bns:"sub-zone;repeat:7;max:0" json:"sub-zone" xml:"sub-zone,attr"`
	EnableChangeChannel                    bool `bns:"enable-change-channel;required:true;max:0" json:"enable-change-channel" xml:"enable-change-channel,attr"`
	RequiredLevel                          int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel                   int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest                 []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck            TendencyFieldRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	RequiredActivatedMainFaction           bool `bns:"required-activated-main-faction;max:0;default:n" json:"required-activated-main-faction" xml:"required-activated-main-faction,attr"`
	RestrictEnterZoneWhenManifestTendency  bool `bns:"restrict-enter-zone-when-manifest-tendency;max:0;default:n" json:"restrict-enter-zone-when-manifest-tendency" xml:"restrict-enter-zone-when-manifest-tendency,attr"`
	StandByDurationMinute                  int16 `bns:"stand-by-duration-minute;required:true;min:3;max:60" json:"stand-by-duration-minute" xml:"stand-by-duration-minute,attr"`
	InProgressDurationMinute               int32 `bns:"in-progress-duration-minute;required:true;min:3;max:1440" json:"in-progress-duration-minute" xml:"in-progress-duration-minute,attr"`
	Tendency1MaxPlayValue                  int8 `bns:"tendency-1-max-play-value;min:1;max:5;default:1" json:"tendency-1-max-play-value" xml:"tendency-1-max-play-value,attr"`
	Tendency2MaxPlayValue                  int8 `bns:"tendency-2-max-play-value;min:1;max:5;default:1" json:"tendency-2-max-play-value" xml:"tendency-2-max-play-value,attr"`
	Tendency3MaxPlayValue                  int8 `bns:"tendency-3-max-play-value;min:1;max:5;default:1" json:"tendency-3-max-play-value" xml:"tendency-3-max-play-value,attr"`
	Tendency1ResetScoreType                TendencyFieldTendency1ResetScoreType `bns:"tendency-1-reset-score-type;max:0;default:tendency-1-2-3" json:"tendency-1-reset-score-type" xml:"tendency-1-reset-score-type,attr"`
	Tendency2ResetScoreType                TendencyFieldTendency2ResetScoreType `bns:"tendency-2-reset-score-type;max:0;default:tendency-1-2-3" json:"tendency-2-reset-score-type" xml:"tendency-2-reset-score-type,attr"`
	Tendency3ResetScoreType                TendencyFieldTendency3ResetScoreType `bns:"tendency-3-reset-score-type;max:0;default:tendency-1-2-3" json:"tendency-3-reset-score-type" xml:"tendency-3-reset-score-type,attr"`
	QuestPackSimpleQuestRefreshMoney       int64 `bns:"quest-pack-simple-quest-refresh-money;required:true;min:1;max:20000000000" json:"quest-pack-simple-quest-refresh-money" xml:"quest-pack-simple-quest-refresh-money,attr"`
	WeeklyTimeTableForAddedReward          []string `bns:"weekly-time-table-for-added-reward;repeat:2;max:0" json:"weekly-time-table-for-added-reward" xml:"weekly-time-table-for-added-reward,attr"`
	WeeklyBonusPointPercent                []int32 `bns:"weekly-bonus-point-percent;repeat:2;max:100;default:0" json:"weekly-bonus-point-percent" xml:"weekly-bonus-point-percent,attr"`
	Group                                  string `bns:"group;max:0" json:"group" xml:"group,attr"`
	EnableInfiniteHyperEnergy              bool `bns:"enable-infinite-hyper-energy;max:0;default:n" json:"enable-infinite-hyper-energy" xml:"enable-infinite-hyper-energy,attr"`
	DisableMoveToArena                     bool `bns:"disable-move-to-arena;max:0;default:n" json:"disable-move-to-arena" xml:"disable-move-to-arena,attr"`
	DisableMoveToSkillTrainingRoom         bool `bns:"disable-move-to-skill-training-room;max:0;default:n" json:"disable-move-to-skill-training-room" xml:"disable-move-to-skill-training-room,attr"`
	EnableChangeFactionCostume             bool `bns:"enable-change-faction-costume;max:0;default:y" json:"enable-change-faction-costume" xml:"enable-change-faction-costume,attr"`
	EnableSetGuildMeetingPlace             bool `bns:"enable-set-guild-meeting-place;max:0;default:y" json:"enable-set-guild-meeting-place" xml:"enable-set-guild-meeting-place,attr"`
	EnableWarpToGuildMember                bool `bns:"enable-warp-to-guild-member;max:0;default:y" json:"enable-warp-to-guild-member" xml:"enable-warp-to-guild-member,attr"`
	EnableWarpToPvpResultOpponent          bool `bns:"enable-warp-to-pvp-result-opponent;max:0;default:y" json:"enable-warp-to-pvp-result-opponent" xml:"enable-warp-to-pvp-result-opponent,attr"`
	TendencyStartKismetName                []string `bns:"tendency-start-kismet-name;repeat:3;max:50" json:"tendency-start-kismet-name" xml:"tendency-start-kismet-name,attr"`
	TendencyEndKismetName                  []string `bns:"tendency-end-kismet-name;repeat:3;max:50" json:"tendency-end-kismet-name" xml:"tendency-end-kismet-name,attr"`
	TendencyFieldName2                     string `bns:"tendency-field-name2;max:0" json:"tendency-field-name2" xml:"tendency-field-name2,attr"`
	TendencyFieldDesc                      string `bns:"tendency-field-desc;max:0" json:"tendency-field-desc" xml:"tendency-field-desc,attr"`
	RewardSummary                          string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	UiTextGrade                            int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	TendencyStandbyMsg                     []string `bns:"tendency-standby-msg;repeat:3;max:0" json:"tendency-standby-msg" xml:"tendency-standby-msg,attr"`
	TendencyStartMsg                       []string `bns:"tendency-start-msg;repeat:3;max:0" json:"tendency-start-msg" xml:"tendency-start-msg,attr"`
	TendencyTimeupAlarmMsg                 []string `bns:"tendency-timeup-alarm-msg;repeat:3;max:0" json:"tendency-timeup-alarm-msg" xml:"tendency-timeup-alarm-msg,attr"`
	TendencyEndMsg                         []string `bns:"tendency-end-msg;repeat:3;max:0" json:"tendency-end-msg" xml:"tendency-end-msg,attr"`
	GuideStandbyMsg                        []string `bns:"guide-standby-msg;repeat:3;max:0" json:"guide-standby-msg" xml:"guide-standby-msg,attr"`
	GuideStartMsg                          []string `bns:"guide-start-msg;repeat:3;max:0" json:"guide-start-msg" xml:"guide-start-msg,attr"`
	GuideTimeupAlarmMsg                    []string `bns:"guide-timeup-alarm-msg;repeat:3;max:0" json:"guide-timeup-alarm-msg" xml:"guide-timeup-alarm-msg,attr"`
	GuideEndMsg                            []string `bns:"guide-end-msg;repeat:3;max:0" json:"guide-end-msg" xml:"guide-end-msg,attr"`
	RecommandLevelMin                      int8 `bns:"recommand-level-min;min:-128;max:127;default:0" json:"recommand-level-min" xml:"recommand-level-min,attr"`
	RecommandLevelMax                      int8 `bns:"recommand-level-max;min:-128;max:127;default:0" json:"recommand-level-max" xml:"recommand-level-max,attr"`
	RecommandMasteryLevelMin               int8 `bns:"recommand-mastery-level-min;min:-128;max:127;default:0" json:"recommand-mastery-level-min" xml:"recommand-mastery-level-min,attr"`
	RecommandMasteryLevelMax               int8 `bns:"recommand-mastery-level-max;min:-128;max:127;default:0" json:"recommand-mastery-level-max" xml:"recommand-mastery-level-max,attr"`
	RecommendAttackPower                   int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	StandardGearWeapon                     string `bns:"standard-gear-weapon;required:true;max:0" json:"standard-gear-weapon" xml:"standard-gear-weapon,attr"`
	DisplayQuests                          []string `bns:"display-quests;repeat:12;max:0" json:"display-quests" xml:"display-quests,attr"`
	Tactic                                 string `bns:"tactic;max:0" json:"tactic" xml:"tactic,attr"`
	RecommendAlias                         string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
	TendencyFieldNormal                    TendencyFieldNormal `bns:"normal" json:"normal" xml:"normal"`
	TendencyFieldBuyudo                    TendencyFieldBuyudo `bns:"buyudo" json:"buyudo" xml:"buyudo"`
}

// 指定表名
func (TendencyField) TableName() string {
	return "TendencyFieldData.xml"
}

// 指定版本
func (TendencyField) TableVersion() string {
	return "0.22"
}


// TendencyFieldRequiredPrecedingQuestCheck 枚举类型定义
type TendencyFieldRequiredPrecedingQuestCheck string

const (
	TendencyFieldRequiredPrecedingQuestCheck_AND TendencyFieldRequiredPrecedingQuestCheck = "and"
	TendencyFieldRequiredPrecedingQuestCheck_OR TendencyFieldRequiredPrecedingQuestCheck = "or"
)

func (t *TendencyFieldRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = TendencyFieldRequiredPrecedingQuestCheck(string(text))
	return nil
}


// TendencyFieldTendency1ResetScoreType 枚举类型定义
type TendencyFieldTendency1ResetScoreType string

const (
	TendencyFieldTendency1ResetScoreType_NONE TendencyFieldTendency1ResetScoreType = "none"
	TendencyFieldTendency1ResetScoreType_TENDENCY_1 TendencyFieldTendency1ResetScoreType = "tendency-1"
	TendencyFieldTendency1ResetScoreType_TENDENCY_2 TendencyFieldTendency1ResetScoreType = "tendency-2"
	TendencyFieldTendency1ResetScoreType_TENDENCY_3 TendencyFieldTendency1ResetScoreType = "tendency-3"
	TendencyFieldTendency1ResetScoreType_TENDENCY_1_2 TendencyFieldTendency1ResetScoreType = "tendency-1-2"
	TendencyFieldTendency1ResetScoreType_TENDENCY_1_3 TendencyFieldTendency1ResetScoreType = "tendency-1-3"
	TendencyFieldTendency1ResetScoreType_TENDENCY_2_3 TendencyFieldTendency1ResetScoreType = "tendency-2-3"
	TendencyFieldTendency1ResetScoreType_TENDENCY_1_2_3 TendencyFieldTendency1ResetScoreType = "tendency-1-2-3"
)

func (t *TendencyFieldTendency1ResetScoreType) UnmarshalText(text []byte) error {
	*t = TendencyFieldTendency1ResetScoreType(string(text))
	return nil
}


// TendencyFieldTendency2ResetScoreType 枚举类型定义
type TendencyFieldTendency2ResetScoreType string

const (
	TendencyFieldTendency2ResetScoreType_NONE TendencyFieldTendency2ResetScoreType = "none"
	TendencyFieldTendency2ResetScoreType_TENDENCY_1 TendencyFieldTendency2ResetScoreType = "tendency-1"
	TendencyFieldTendency2ResetScoreType_TENDENCY_2 TendencyFieldTendency2ResetScoreType = "tendency-2"
	TendencyFieldTendency2ResetScoreType_TENDENCY_3 TendencyFieldTendency2ResetScoreType = "tendency-3"
	TendencyFieldTendency2ResetScoreType_TENDENCY_1_2 TendencyFieldTendency2ResetScoreType = "tendency-1-2"
	TendencyFieldTendency2ResetScoreType_TENDENCY_1_3 TendencyFieldTendency2ResetScoreType = "tendency-1-3"
	TendencyFieldTendency2ResetScoreType_TENDENCY_2_3 TendencyFieldTendency2ResetScoreType = "tendency-2-3"
	TendencyFieldTendency2ResetScoreType_TENDENCY_1_2_3 TendencyFieldTendency2ResetScoreType = "tendency-1-2-3"
)

func (t *TendencyFieldTendency2ResetScoreType) UnmarshalText(text []byte) error {
	*t = TendencyFieldTendency2ResetScoreType(string(text))
	return nil
}


// TendencyFieldTendency3ResetScoreType 枚举类型定义
type TendencyFieldTendency3ResetScoreType string

const (
	TendencyFieldTendency3ResetScoreType_NONE TendencyFieldTendency3ResetScoreType = "none"
	TendencyFieldTendency3ResetScoreType_TENDENCY_1 TendencyFieldTendency3ResetScoreType = "tendency-1"
	TendencyFieldTendency3ResetScoreType_TENDENCY_2 TendencyFieldTendency3ResetScoreType = "tendency-2"
	TendencyFieldTendency3ResetScoreType_TENDENCY_3 TendencyFieldTendency3ResetScoreType = "tendency-3"
	TendencyFieldTendency3ResetScoreType_TENDENCY_1_2 TendencyFieldTendency3ResetScoreType = "tendency-1-2"
	TendencyFieldTendency3ResetScoreType_TENDENCY_1_3 TendencyFieldTendency3ResetScoreType = "tendency-1-3"
	TendencyFieldTendency3ResetScoreType_TENDENCY_2_3 TendencyFieldTendency3ResetScoreType = "tendency-2-3"
	TendencyFieldTendency3ResetScoreType_TENDENCY_1_2_3 TendencyFieldTendency3ResetScoreType = "tendency-1-2-3"
)

func (t *TendencyFieldTendency3ResetScoreType) UnmarshalText(text []byte) error {
	*t = TendencyFieldTendency3ResetScoreType(string(text))
	return nil
}


// TendencyFieldNormal 子结构
type TendencyFieldNormal struct {
}

// TendencyFieldBuyudo 子结构
type TendencyFieldBuyudo struct {
	PlayableTime                             string `bns:"playable-time;max:0" json:"playable-time" xml:"playable-time,attr"`
	CheckScoreRequiredMinFactionMemberCount  int16 `bns:"check-score-required-min-faction-member-count;min:-32768;max:32767;default:6" json:"check-score-required-min-faction-member-count" xml:"check-score-required-min-faction-member-count,attr"`
	Tendency1Faction1WarfareBoss             []string `bns:"tendency-1-faction1-warfare-boss;repeat:5;max:0" json:"tendency-1-faction1-warfare-boss" xml:"tendency-1-faction1-warfare-boss,attr"`
	Tendency1Faction2WarfareBoss             []string `bns:"tendency-1-faction2-warfare-boss;repeat:5;max:0" json:"tendency-1-faction2-warfare-boss" xml:"tendency-1-faction2-warfare-boss,attr"`
	Tendency2Faction1WarfareBoss             []string `bns:"tendency-2-faction1-warfare-boss;repeat:5;max:0" json:"tendency-2-faction1-warfare-boss" xml:"tendency-2-faction1-warfare-boss,attr"`
	Tendency2Faction2WarfareBoss             []string `bns:"tendency-2-faction2-warfare-boss;repeat:5;max:0" json:"tendency-2-faction2-warfare-boss" xml:"tendency-2-faction2-warfare-boss,attr"`
	Tendency3WarfareBoss                     []string `bns:"tendency-3-warfare-boss;repeat:5;max:0" json:"tendency-3-warfare-boss" xml:"tendency-3-warfare-boss,attr"`
	Tendency1Faction1WarfareQuest            []string `bns:"tendency-1-faction1-warfare-quest;repeat:5;max:0" json:"tendency-1-faction1-warfare-quest" xml:"tendency-1-faction1-warfare-quest,attr"`
	Tendency1Faction2WarfareQuest            []string `bns:"tendency-1-faction2-warfare-quest;repeat:5;max:0" json:"tendency-1-faction2-warfare-quest" xml:"tendency-1-faction2-warfare-quest,attr"`
	Tendency2Faction1WarfareQuest            []string `bns:"tendency-2-faction1-warfare-quest;repeat:5;max:0" json:"tendency-2-faction1-warfare-quest" xml:"tendency-2-faction1-warfare-quest,attr"`
	Tendency2Faction2WarfareQuest            []string `bns:"tendency-2-faction2-warfare-quest;repeat:5;max:0" json:"tendency-2-faction2-warfare-quest" xml:"tendency-2-faction2-warfare-quest,attr"`
	Tendency3Faction1WarfareQuest            []string `bns:"tendency-3-faction1-warfare-quest;repeat:5;max:0" json:"tendency-3-faction1-warfare-quest" xml:"tendency-3-faction1-warfare-quest,attr"`
	Tendency3Faction2WarfareQuest            []string `bns:"tendency-3-faction2-warfare-quest;repeat:5;max:0" json:"tendency-3-faction2-warfare-quest" xml:"tendency-3-faction2-warfare-quest,attr"`
	Tendency1Faction1SubQuest                []string `bns:"tendency-1-faction1-sub-quest;repeat:5;max:0" json:"tendency-1-faction1-sub-quest" xml:"tendency-1-faction1-sub-quest,attr"`
	Tendency1Faction2SubQuest                []string `bns:"tendency-1-faction2-sub-quest;repeat:5;max:0" json:"tendency-1-faction2-sub-quest" xml:"tendency-1-faction2-sub-quest,attr"`
	Tendency2Faction1SubQuest                []string `bns:"tendency-2-faction1-sub-quest;repeat:5;max:0" json:"tendency-2-faction1-sub-quest" xml:"tendency-2-faction1-sub-quest,attr"`
	Tendency2Faction2SubQuest                []string `bns:"tendency-2-faction2-sub-quest;repeat:5;max:0" json:"tendency-2-faction2-sub-quest" xml:"tendency-2-faction2-sub-quest,attr"`
	Tendency3Faction1SubQuest                []string `bns:"tendency-3-faction1-sub-quest;repeat:5;max:0" json:"tendency-3-faction1-sub-quest" xml:"tendency-3-faction1-sub-quest,attr"`
	Tendency3Faction2SubQuest                []string `bns:"tendency-3-faction2-sub-quest;repeat:5;max:0" json:"tendency-3-faction2-sub-quest" xml:"tendency-3-faction2-sub-quest,attr"`
	Faction1KillQuest                        string `bns:"faction1-kill-quest;max:0" json:"faction1-kill-quest" xml:"faction1-kill-quest,attr"`
	Faction2KillQuest                        string `bns:"faction2-kill-quest;max:0" json:"faction2-kill-quest" xml:"faction2-kill-quest,attr"`
	DefeatFieldPlayPointBonusPercent         int32 `bns:"defeat-field-play-point-bonus-percent;max:100;default:0" json:"defeat-field-play-point-bonus-percent" xml:"defeat-field-play-point-bonus-percent,attr"`
	DefeatFactionScoreBonusPercent           int32 `bns:"defeat-faction-score-bonus-percent;max:1000;default:0" json:"defeat-faction-score-bonus-percent" xml:"defeat-faction-score-bonus-percent,attr"`
	DefeatBonusPointPercent                  int32 `bns:"defeat-bonus-point-percent;max:100;default:0" json:"defeat-bonus-point-percent" xml:"defeat-bonus-point-percent,attr"`
	ReentranceFaction1Spawn                  string `bns:"reentrance-faction1-spawn;max:0" json:"reentrance-faction1-spawn" xml:"reentrance-faction1-spawn,attr"`
	ReentranceFaction2Spawn                  string `bns:"reentrance-faction2-spawn;max:0" json:"reentrance-faction2-spawn" xml:"reentrance-faction2-spawn,attr"`
}
