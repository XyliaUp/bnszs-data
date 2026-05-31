package game

import (
	"bnszs-data/models"
)

// PartyBattleFieldZone 模型
type PartyBattleFieldZone struct {
	models.Record
	Id                                  int16 `bns:"id;key:true;required:true;min:1;max:31999" json:"id" xml:"id,attr"`
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                                string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	PcMax                               int16 `bns:"pc-max;max:12;default:0" json:"pc-max" xml:"pc-max,attr"`
	RequiredLevel                       int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel                int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	EnableTeamMatching                  bool `bns:"enable-team-matching;max:0;default:n" json:"enable-team-matching" xml:"enable-team-matching,attr"`
	EnableUnratedMatching               bool `bns:"enable-unrated-matching;max:0;default:n" json:"enable-unrated-matching" xml:"enable-unrated-matching,attr"`
	EnableUnratedJoin                   bool `bns:"enable-unrated-join;max:0;default:n" json:"enable-unrated-join" xml:"enable-unrated-join,attr"`
	RequiredMemberCountTeamMatching     int8 `bns:"required-member-count-team-matching;min:2;max:6;default:6" json:"required-member-count-team-matching" xml:"required-member-count-team-matching,attr"`
	AvailableSoloMatchingWeeklyTime     string `bns:"available-solo-matching-weekly-time;max:0" json:"available-solo-matching-weekly-time" xml:"available-solo-matching-weekly-time,attr"`
	AvailableTeamMatchingWeeklyTime     string `bns:"available-team-matching-weekly-time;max:0" json:"available-team-matching-weekly-time" xml:"available-team-matching-weekly-time,attr"`
	AvailableRandomMatchingWeeklyTime   string `bns:"available-random-matching-weekly-time;max:0" json:"available-random-matching-weekly-time" xml:"available-random-matching-weekly-time,attr"`
	DisableCalcRatingScoreWeeklyTime    string `bns:"disable-calc-rating-score-weekly-time;max:0" json:"disable-calc-rating-score-weekly-time" xml:"disable-calc-rating-score-weekly-time,attr"`
	TimeEffectWeeklyTime                string `bns:"time-effect-weekly-time;max:0" json:"time-effect-weekly-time" xml:"time-effect-weekly-time,attr"`
	TimeEffectWeeklyName                string `bns:"time-effect-weekly-name;max:0" json:"time-effect-weekly-name" xml:"time-effect-weekly-name,attr"`
	ReadyDurationSecond                 int16 `bns:"ready-duration-second;min:-32768;max:32767;default:80" json:"ready-duration-second" xml:"ready-duration-second,attr"`
	PlayDurationSecond                  int16 `bns:"play-duration-second;min:-32768;max:32767;default:600" json:"play-duration-second" xml:"play-duration-second,attr"`
	NoGameDecisionDurationSecond        int16 `bns:"no-game-decision-duration-second;min:-32768;max:32767;default:300" json:"no-game-decision-duration-second" xml:"no-game-decision-duration-second,attr"`
	EnterAlphaSidePcSpawn               string `bns:"enter-alpha-side-pc-spawn;required:true;max:0" json:"enter-alpha-side-pc-spawn" xml:"enter-alpha-side-pc-spawn,attr"`
	EnterBetaSidePcSpawn                string `bns:"enter-beta-side-pc-spawn;required:true;max:0" json:"enter-beta-side-pc-spawn" xml:"enter-beta-side-pc-spawn,attr"`
	StartAlphaSidePcSpawn               string `bns:"start-alpha-side-pc-spawn;required:true;max:0" json:"start-alpha-side-pc-spawn" xml:"start-alpha-side-pc-spawn,attr"`
	StartBetaSidePcSpawn                string `bns:"start-beta-side-pc-spawn;required:true;max:0" json:"start-beta-side-pc-spawn" xml:"start-beta-side-pc-spawn,attr"`
	RespawnDelay                        string `bns:"respawn-delay;min:-2147483647;default:0" json:"respawn-delay" xml:"respawn-delay,attr"`
	AlphaSideRespawn                    string `bns:"alpha-side-respawn;required:true;max:0" json:"alpha-side-respawn" xml:"alpha-side-respawn,attr"`
	BetaSideRespawn                     string `bns:"beta-side-respawn;required:true;max:0" json:"beta-side-respawn" xml:"beta-side-respawn,attr"`
	SetEnvTime                          []int16 `bns:"set-env-time;repeat:10;min:-32768;max:32767;default:0" json:"set-env-time" xml:"set-env-time,attr"`
	SetEnv2Target                       []string `bns:"set-env2-target;repeat:10;max:0" json:"set-env2-target" xml:"set-env2-target,attr"`
	SetEnvOperation                     PartyBattleFieldZoneSetEnvOperation `bns:"set-env-operation;repeat:10;max:0;default:none" json:"set-env-operation" xml:"set-env-operation,attr"`
	SetEnvOperationMessage              string `bns:"set-env-operation-message;max:0" json:"set-env-operation-message" xml:"set-env-operation-message,attr"`
	Group                               string `bns:"group;max:0" json:"group" xml:"group,attr"`
	ZoneName2                           string `bns:"zone-name2;required:true;max:0" json:"zone-name2" xml:"zone-name2,attr"`
	ZoneDesc                            string `bns:"zone-desc;required:true;max:0" json:"zone-desc" xml:"zone-desc,attr"`
	ArenaMinimap                        string `bns:"arena-minimap;max:256" json:"arena-minimap" xml:"arena-minimap,attr"`
	KillScore                           int16 `bns:"kill-score;min:-32768;max:32767;default:0" json:"kill-score" xml:"kill-score,attr"`
	GoalScore                           int16 `bns:"goal-score;min:-32768;max:32767;default:0" json:"goal-score" xml:"goal-score,attr"`
	EnableInfiniteHyperEnergy           bool `bns:"enable-infinite-hyper-energy;max:0;default:n" json:"enable-infinite-hyper-energy" xml:"enable-infinite-hyper-energy,attr"`
	RewardSummary                       string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	UiFilterAttractionQuestOnly         bool `bns:"ui-filter-attraction-quest-only;max:0;default:n" json:"ui-filter-attraction-quest-only" xml:"ui-filter-attraction-quest-only,attr"`
	ZoneSubDesc                         string `bns:"zone-sub-desc;required:true;max:0" json:"zone-sub-desc" xml:"zone-sub-desc,attr"`
	WeeklyTimeTableForAddedReward       []string `bns:"weekly-time-table-for-added-reward;repeat:2;max:0" json:"weekly-time-table-for-added-reward" xml:"weekly-time-table-for-added-reward,attr"`
	BonusPointPercent                   []int32 `bns:"bonus-point-percent;repeat:2;max:400;default:0" json:"bonus-point-percent" xml:"bonus-point-percent,attr"`
	BonusExpPercent                     []int32 `bns:"bonus-exp-percent;repeat:2;max:400;default:0" json:"bonus-exp-percent" xml:"bonus-exp-percent,attr"`
	VoteDurationSecond                  int16 `bns:"vote-duration-second;min:-32768;max:32767;default:0" json:"vote-duration-second" xml:"vote-duration-second,attr"`
	VoteRewardPoint                     int32 `bns:"vote-reward-point;default:0" json:"vote-reward-point" xml:"vote-reward-point,attr"`
	VoteRewardExp                       int32 `bns:"vote-reward-exp;default:0" json:"vote-reward-exp" xml:"vote-reward-exp,attr"`
	ZoneEnterKismetSequenceName         []string `bns:"zone-enter-kismet-sequence-name;repeat:3;max:50" json:"zone-enter-kismet-sequence-name" xml:"zone-enter-kismet-sequence-name,attr"`
	ResultKismetSequenceName            string `bns:"result-kismet-sequence-name;max:50" json:"result-kismet-sequence-name" xml:"result-kismet-sequence-name,attr"`
	NotifyMsgScoreValue                 []int16 `bns:"notify-msg-score-value;repeat:3;min:-32768;max:32767;default:0" json:"notify-msg-score-value" xml:"notify-msg-score-value,attr"`
	PartyBattleFieldZoneOccupationWar   PartyBattleFieldZoneOccupationWar `bns:"occupation-war" json:"occupation-war" xml:"occupation-war"`
	PartyBattleFieldZoneCaptureTheFlag  PartyBattleFieldZoneCaptureTheFlag `bns:"capture-the-flag" json:"capture-the-flag" xml:"capture-the-flag"`
	PartyBattleFieldZoneLeadTheBall     PartyBattleFieldZoneLeadTheBall `bns:"lead-the-ball" json:"lead-the-ball" xml:"lead-the-ball"`
}

// 指定表名
func (PartyBattleFieldZone) TableName() string {
	return "PartyBattleFieldZoneData.xml"
}

// 指定版本
func (PartyBattleFieldZone) TableVersion() string {
	return "1.22"
}


// PartyBattleFieldZoneSetEnvOperation 枚举类型定义
type PartyBattleFieldZoneSetEnvOperation string

const (
	PartyBattleFieldZoneSetEnvOperation_NONE PartyBattleFieldZoneSetEnvOperation = "none"
	PartyBattleFieldZoneSetEnvOperation_OPEN PartyBattleFieldZoneSetEnvOperation = "open"
	PartyBattleFieldZoneSetEnvOperation_CLOSE PartyBattleFieldZoneSetEnvOperation = "close"
	PartyBattleFieldZoneSetEnvOperation_ENABLE PartyBattleFieldZoneSetEnvOperation = "enable"
	PartyBattleFieldZoneSetEnvOperation_DISABLE PartyBattleFieldZoneSetEnvOperation = "disable"
)

func (t *PartyBattleFieldZoneSetEnvOperation) UnmarshalText(text []byte) error {
	*t = PartyBattleFieldZoneSetEnvOperation(string(text))
	return nil
}


// PartyBattleFieldZoneOccupationWar 子结构
type PartyBattleFieldZoneOccupationWar struct {
	ControlPoint               []string `bns:"control-point;repeat:5;max:0" json:"control-point" xml:"control-point,attr"`
	WholeOccupationBonusScore  int16 `bns:"whole-occupation-bonus-score;min:-32768;max:32767;default:0" json:"whole-occupation-bonus-score" xml:"whole-occupation-bonus-score,attr"`
}

// PartyBattleFieldZoneCaptureTheFlag 子结构
type PartyBattleFieldZoneCaptureTheFlag struct {
	FlagSpawnEnv                       string `bns:"flag-spawn-env;max:0" json:"flag-spawn-env" xml:"flag-spawn-env,attr"`
	FlagSpawnEnvRespawnDurationSecond  []int16 `bns:"flag-spawn-env-respawn-duration-second;repeat:5;min:-32768;max:32767;default:60" json:"flag-spawn-env-respawn-duration-second" xml:"flag-spawn-env-respawn-duration-second,attr"`
	FlagSpawnLimitCount                int8 `bns:"flag-spawn-limit-count;min:1;max:5;default:5" json:"flag-spawn-limit-count" xml:"flag-spawn-limit-count,attr"`
	AlphaControlPoint                  []string `bns:"alpha-control-point;repeat:3;max:0" json:"alpha-control-point" xml:"alpha-control-point,attr"`
	BetaControlPoint                   []string `bns:"beta-control-point;repeat:3;max:0" json:"beta-control-point" xml:"beta-control-point,attr"`
	DoubleOccupationBonusScore         int16 `bns:"double-occupation-bonus-score;min:-32768;max:32767;default:0" json:"double-occupation-bonus-score" xml:"double-occupation-bonus-score,attr"`
	VoteDelaySecond                    int16 `bns:"vote-delay-second;min:-32768;max:32767;default:0" json:"vote-delay-second" xml:"vote-delay-second,attr"`
}

// PartyBattleFieldZoneLeadTheBall 子结构
type PartyBattleFieldZoneLeadTheBall struct {
	ArrowControlPoint                    []string `bns:"arrow-control-point;repeat:6;max:0" json:"arrow-control-point" xml:"arrow-control-point,attr"`
	OpeningTipOffControlPoint            string `bns:"opening-tip-off-control-point;max:0" json:"opening-tip-off-control-point" xml:"opening-tip-off-control-point,attr"`
	AlphaGoalPost                        string `bns:"alpha-goal-post;max:0" json:"alpha-goal-post" xml:"alpha-goal-post,attr"`
	BetaGoalPost                         string `bns:"beta-goal-post;max:0" json:"beta-goal-post" xml:"beta-goal-post,attr"`
	GoalPostEnableDelaySecond            int16 `bns:"goal-post-enable-delay-second;min:-32768;max:32767;default:0" json:"goal-post-enable-delay-second" xml:"goal-post-enable-delay-second,attr"`
	BallSpawnMaxCount                    int8 `bns:"ball-spawn-max-count;min:-128;max:20;default:0" json:"ball-spawn-max-count" xml:"ball-spawn-max-count,attr"`
	InitBallSpawnDelaySecond             int16 `bns:"init-ball-spawn-delay-second;min:-32768;max:32767;default:0" json:"init-ball-spawn-delay-second" xml:"init-ball-spawn-delay-second,attr"`
	BallNpcId                            string `bns:"ball-npc-id;max:0" json:"ball-npc-id" xml:"ball-npc-id,attr"`
	PlaySectionDurationSecond            []int16 `bns:"play-section-duration-second;repeat:2;min:-32768;max:32767;default:0" json:"play-section-duration-second" xml:"play-section-duration-second,attr"`
	BallSpawnIntervalSecond              []int16 `bns:"ball-spawn-interval-second;repeat:3;min:-32768;max:32767;default:0" json:"ball-spawn-interval-second" xml:"ball-spawn-interval-second,attr"`
	BallSpeedEffect                      []string `bns:"ball-speed-effect;repeat:3;max:0" json:"ball-speed-effect" xml:"ball-speed-effect,attr"`
	GoalInScore                          []int16 `bns:"goal-in-score;repeat:3;min:-32768;max:32767;default:0" json:"goal-in-score" xml:"goal-in-score,attr"`
	ConsecutiveGoalBonus                 []int16 `bns:"consecutive-goal-bonus;repeat:3;min:-32768;max:32767;default:0" json:"consecutive-goal-bonus" xml:"consecutive-goal-bonus,attr"`
	ConsecutiveGoalBonusDurationSecond   int16 `bns:"consecutive-goal-bonus-duration-second;min:-32768;max:32767;default:0" json:"consecutive-goal-bonus-duration-second" xml:"consecutive-goal-bonus-duration-second,attr"`
	GoalInEffect                         []string `bns:"goal-in-effect;repeat:2;max:0" json:"goal-in-effect" xml:"goal-in-effect,attr"`
	FriendGoalInKismetName               string `bns:"friend-goal-in-kismet-name;max:256" json:"friend-goal-in-kismet-name" xml:"friend-goal-in-kismet-name,attr"`
	EnemyGoalInKismetName                string `bns:"enemy-goal-in-kismet-name;max:256" json:"enemy-goal-in-kismet-name" xml:"enemy-goal-in-kismet-name,attr"`
	FriendAlphaGoalPostKismetName        string `bns:"friend-alpha-goal-post-kismet-name;max:256" json:"friend-alpha-goal-post-kismet-name" xml:"friend-alpha-goal-post-kismet-name,attr"`
	FriendBetaGoalPostKismetName         string `bns:"friend-beta-goal-post-kismet-name;max:256" json:"friend-beta-goal-post-kismet-name" xml:"friend-beta-goal-post-kismet-name,attr"`
	EnemyAlphaGoalPostKismetName         string `bns:"enemy-alpha-goal-post-kismet-name;max:256" json:"enemy-alpha-goal-post-kismet-name" xml:"enemy-alpha-goal-post-kismet-name,attr"`
	EnemyBetaGoalPostKismetName          string `bns:"enemy-beta-goal-post-kismet-name;max:256" json:"enemy-beta-goal-post-kismet-name" xml:"enemy-beta-goal-post-kismet-name,attr"`
	FriendAlphaGoalPostGoalInKismetName  string `bns:"friend-alpha-goal-post-goal-in-kismet-name;max:256" json:"friend-alpha-goal-post-goal-in-kismet-name" xml:"friend-alpha-goal-post-goal-in-kismet-name,attr"`
	FriendBetaGoalPostGoalInKismetName   string `bns:"friend-beta-goal-post-goal-in-kismet-name;max:256" json:"friend-beta-goal-post-goal-in-kismet-name" xml:"friend-beta-goal-post-goal-in-kismet-name,attr"`
	EnemyAlphaGoalPostGoalInKismetName   string `bns:"enemy-alpha-goal-post-goal-in-kismet-name;max:256" json:"enemy-alpha-goal-post-goal-in-kismet-name" xml:"enemy-alpha-goal-post-goal-in-kismet-name,attr"`
	EnemyBetaGoalPostGoalInKismetName    string `bns:"enemy-beta-goal-post-goal-in-kismet-name;max:256" json:"enemy-beta-goal-post-goal-in-kismet-name" xml:"enemy-beta-goal-post-goal-in-kismet-name,attr"`
}
