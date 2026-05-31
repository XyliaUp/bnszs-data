package game

import (
	"bnszs-data/models"
)

// Ranking2Season 模型
type Ranking2Season struct {
	models.Record
	Id                        int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SeasonGroup               string `bns:"season-group;max:0" json:"season-group" xml:"season-group,attr"`
	SeasonNumber              int8 `bns:"season-number;min:1;max:10;default:0" json:"season-number" xml:"season-number,attr"`
	SeasonType                Ranking2SeasonSeasonType `bns:"season-type;max:0;default:normal" json:"season-type" xml:"season-type,attr"`
	Name                      string `bns:"name;max:70" json:"name" xml:"name,attr"`
	NameEn                    string `bns:"name-en;max:70" json:"name-en" xml:"name-en,attr"`
	NameFr                    string `bns:"name-fr;max:70" json:"name-fr" xml:"name-fr,attr"`
	NameDe                    string `bns:"name-de;max:70" json:"name-de" xml:"name-de,attr"`
	NamePt                    string `bns:"name-pt;max:70" json:"name-pt" xml:"name-pt,attr"`
	NameTh                    string `bns:"name-th;max:70" json:"name-th" xml:"name-th,attr"`
	NameVn                    string `bns:"name-vn;max:70" json:"name-vn" xml:"name-vn,attr"`
	NameText                  string `bns:"name-text;max:0" json:"name-text" xml:"name-text,attr"`
	JobRanking                bool `bns:"job-ranking;max:0;default:n" json:"job-ranking" xml:"job-ranking,attr"`
	TotalSeason               string `bns:"total-season;max:0" json:"total-season" xml:"total-season,attr"`
	SeasonSchedule            []string `bns:"season-schedule;repeat:20;max:0" json:"season-schedule" xml:"season-schedule,attr"`
	MainSeasonSchedule        string `bns:"main-season-schedule;max:0" json:"main-season-schedule" xml:"main-season-schedule,attr"`
	SeasonRepresentativeIcon  string `bns:"season-representative-icon;max:256" json:"season-representative-icon" xml:"season-representative-icon,attr"`
	ListBackgroundImageset    string `bns:"list-background-imageset;max:256" json:"list-background-imageset" xml:"list-background-imageset,attr"`
}

// 指定表名
func (Ranking2Season) TableName() string {
	return "Ranking2SeasonData.xml"
}

// 指定版本
func (Ranking2Season) TableVersion() string {
	return "9.3"
}


// Ranking2SeasonSeasonType 枚举类型定义
type Ranking2SeasonSeasonType string

const (
	Ranking2SeasonSeasonType_INVALID Ranking2SeasonSeasonType = "invalid"
	Ranking2SeasonSeasonType_NORMAL Ranking2SeasonSeasonType = "normal"
	Ranking2SeasonSeasonType_FREE Ranking2SeasonSeasonType = "free"
)

func (t *Ranking2SeasonSeasonType) UnmarshalText(text []byte) error {
	*t = Ranking2SeasonSeasonType(string(text))
	return nil
}

