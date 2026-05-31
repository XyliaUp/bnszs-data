package game

import (
	"bnszs-data/models"
)

// Ranking2SeasonGroup 模型
type Ranking2SeasonGroup struct {
	models.Record
	Id                        int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Contents                  string `bns:"contents;max:0" json:"contents" xml:"contents,attr"`
	Season                    []string `bns:"season;repeat:10;max:0" json:"season" xml:"season,attr"`
	MainSeason                string `bns:"main-season;max:0" json:"main-season" xml:"main-season,attr"`
	ContentsScoreType         Ranking2SeasonGroupContentsScoreType `bns:"contents-score-type;max:0;default:contents-single" json:"contents-score-type" xml:"contents-score-type,attr"`
	Dungeon                   string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
	TierContentsSeasons       []string `bns:"tier-contents-seasons;repeat:15;max:0" json:"tier-contents-seasons" xml:"tier-contents-seasons,attr"`
	Tier                      string `bns:"tier;max:0" json:"tier" xml:"tier,attr"`
	MinAccumulateReward       int64 `bns:"min-accumulate-reward;min:-9223372036854775807;max:9223372036854775807;default:0" json:"min-accumulate-reward" xml:"min-accumulate-reward,attr"`
	MinAccumulateRewardRange  int16 `bns:"min-accumulate-reward-range;max:10000;default:0" json:"min-accumulate-reward-range" xml:"min-accumulate-reward-range,attr"`
}

// 指定表名
func (Ranking2SeasonGroup) TableName() string {
	return "Ranking2SeasonGroupData.xml"
}

// 指定版本
func (Ranking2SeasonGroup) TableVersion() string {
	return "4.0"
}


// Ranking2SeasonGroupContentsScoreType 枚举类型定义
type Ranking2SeasonGroupContentsScoreType string

const (
	Ranking2SeasonGroupContentsScoreType_INVALID Ranking2SeasonGroupContentsScoreType = "invalid"
	Ranking2SeasonGroupContentsScoreType_CONTENTS_SINGLE Ranking2SeasonGroupContentsScoreType = "contents-single"
	Ranking2SeasonGroupContentsScoreType_CONTENTS_TOTAL Ranking2SeasonGroupContentsScoreType = "contents-total"
	Ranking2SeasonGroupContentsScoreType_TIER_TOTAL Ranking2SeasonGroupContentsScoreType = "tier-total"
)

func (t *Ranking2SeasonGroupContentsScoreType) UnmarshalText(text []byte) error {
	*t = Ranking2SeasonGroupContentsScoreType(string(text))
	return nil
}

