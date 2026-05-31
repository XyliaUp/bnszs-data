package game

import (
	"bnszs-data/models"
)

// Duel 模型
type Duel struct {
	models.Record
	Alias                                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Group                                          string `bns:"group;max:0" json:"group" xml:"group,attr"`
	DuelType                                       DuelDuelType `bns:"duel-type;required:true;max:0" json:"duel-type" xml:"duel-type,attr"`
	MaxRoundCount                                  int8 `bns:"max-round-count;min:1;max:10;default:1" json:"max-round-count" xml:"max-round-count,attr"`
	RoundWinCount                                  int8 `bns:"round-win-count;max:5;default:0" json:"round-win-count" xml:"round-win-count,attr"`
	RoundCount                                     int8 `bns:"round-count;min:1;max:10;default:1" json:"round-count" xml:"round-count,attr"`
	RoundStartCountdownDuration                    string `bns:"round-start-countdown-duration;min:1000;max:120000;default:5000" json:"round-start-countdown-duration" xml:"round-start-countdown-duration,attr"`
	RoundPreparationDuration                       string `bns:"round-preparation-duration;min:1000;max:120000;default:20000" json:"round-preparation-duration" xml:"round-preparation-duration,attr"`
	RoundDuration                                  string `bns:"round-duration;min:1000;max:1200000;default:60000" json:"round-duration" xml:"round-duration,attr"`
	RoundRestartDuration                           string `bns:"round-restart-duration;min:1000;max:120000;default:40000" json:"round-restart-duration" xml:"round-restart-duration,attr"`
	Zone                                           string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	ArenaOutsideAlphaSidePcSpawn                   []string `bns:"arena-outside-alpha-side-pc-spawn;repeat:3;max:0" json:"arena-outside-alpha-side-pc-spawn" xml:"arena-outside-alpha-side-pc-spawn,attr"`
	ArenaOutsideBetaSidePcSpawn                    []string `bns:"arena-outside-beta-side-pc-spawn;repeat:3;max:0" json:"arena-outside-beta-side-pc-spawn" xml:"arena-outside-beta-side-pc-spawn,attr"`
	Effect                                         string `bns:"effect;max:0" json:"effect" xml:"effect,attr"`
	IsUnratedMatch                                 bool `bns:"is-unrated-match;max:0;default:n" json:"is-unrated-match" xml:"is-unrated-match,attr"`
	LoadingDescription1                            string `bns:"loading-description-1;max:0" json:"loading-description-1" xml:"loading-description-1,attr"`
	LoadingDescription2                            string `bns:"loading-description-2;max:0" json:"loading-description-2" xml:"loading-description-2,attr"`
	LoadingIcon                                    models.Icon `bns:"loading-icon;max:32767" json:"loading-icon" xml:"loading-icon,attr"`
	Boast                                          string `bns:"boast;max:0" json:"boast" xml:"boast,attr"`
	AttractionQuest                                []string `bns:"attraction-quest;repeat:5;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
	UiFilterAttractionQuestOnly                    bool `bns:"ui-filter-attraction-quest-only;max:0;default:n" json:"ui-filter-attraction-quest-only" xml:"ui-filter-attraction-quest-only,attr"`
	DuelName2                                      string `bns:"duel-name2;max:0" json:"duel-name2" xml:"duel-name2,attr"`
	DuelDesc                                       string `bns:"duel-desc;max:0" json:"duel-desc" xml:"duel-desc,attr"`
	RewardSummary                                  string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	WeeklyTimeTableForAddedReward                  []string `bns:"weekly-time-table-for-added-reward;repeat:2;max:0" json:"weekly-time-table-for-added-reward" xml:"weekly-time-table-for-added-reward,attr"`
	BonusPointPercent                              []int32 `bns:"bonus-point-percent;repeat:2;max:400;default:0" json:"bonus-point-percent" xml:"bonus-point-percent,attr"`
	BonusExpPercent                                []int32 `bns:"bonus-exp-percent;repeat:2;max:400;default:0" json:"bonus-exp-percent" xml:"bonus-exp-percent,attr"`
	CameraWorldPosIndex                            int8 `bns:"camera-world-pos-index;max:100;default:0" json:"camera-world-pos-index" xml:"camera-world-pos-index,attr"`
	DisableCalcRatingScoreWeeklyTime               string `bns:"disable-calc-rating-score-weekly-time;max:0" json:"disable-calc-rating-score-weekly-time" xml:"disable-calc-rating-score-weekly-time,attr"`
	AvailableNormalMatchingWeeklyTime              string `bns:"available-normal-matching-weekly-time;max:0" json:"available-normal-matching-weekly-time" xml:"available-normal-matching-weekly-time,attr"`
	AvailableIngameChampionshipMatchingWeeklyTime  string `bns:"available-ingame-championship-matching-weekly-time;max:0" json:"available-ingame-championship-matching-weekly-time" xml:"available-ingame-championship-matching-weekly-time,attr"`
	IsChampionship                                 bool `bns:"is-championship;max:0;default:n" json:"is-championship" xml:"is-championship,attr"`
}

// 指定表名
func (Duel) TableName() string {
	return "DuelData.xml"
}

// 指定版本
func (Duel) TableVersion() string {
	return "0.35"
}


// DuelDuelType 枚举类型定义
type DuelDuelType string

const (
	DuelDuelType_NONE DuelDuelType = "none"
	DuelDuelType_DEATH_MATCH_1VS1 DuelDuelType = "death-match-1vs1"
	DuelDuelType_TAG_MATCH_3VS3 DuelDuelType = "tag-match-3vs3"
)

func (t *DuelDuelType) UnmarshalText(text []byte) error {
	*t = DuelDuelType(string(text))
	return nil
}

