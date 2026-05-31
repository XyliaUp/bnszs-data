package game

import (
	"bnszs-data/models"
)

// Cinematic 模型
type Cinematic struct {
	models.Record
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	CinemaName              string `bns:"cinema-name;max:256" json:"cinema-name" xml:"cinema-name,attr"`
	CinemaResourceName      string `bns:"cinema-resource-name;max:256" json:"cinema-resource-name" xml:"cinema-resource-name,attr"`
	TeenCinemaName          string `bns:"teen-cinema-name;max:256" json:"teen-cinema-name" xml:"teen-cinema-name,attr"`
	TeenCinemaResourceName  string `bns:"teen-cinema-resource-name;max:256" json:"teen-cinema-resource-name" xml:"teen-cinema-resource-name,attr"`
	Costume                 string `bns:"costume;max:0" json:"costume" xml:"costume,attr"`
	Skippable               CinematicSkippable `bns:"skippable;max:0;default:none" json:"skippable" xml:"skippable,attr"`
	PointCamera             bool `bns:"point-camera;max:0;default:n" json:"point-camera" xml:"point-camera,attr"`
	NameplateVisible        bool `bns:"nameplate-visible;max:0;default:y" json:"nameplate-visible" xml:"nameplate-visible,attr"`
}

// 指定表名
func (Cinematic) TableName() string {
	return "CinematicData.xml"
}

// 指定版本
func (Cinematic) TableVersion() string {
	return "1.1"
}


// CinematicSkippable 枚举类型定义
type CinematicSkippable string

const (
	CinematicSkippable_NONE CinematicSkippable = "none"
	CinematicSkippable_SKIP CinematicSkippable = "skip"
	CinematicSkippable_PARTY_SKIP CinematicSkippable = "party-skip"
	CinematicSkippable_TEAM_SKIP CinematicSkippable = "team-skip"
	CinematicSkippable_AUTO_SKIP CinematicSkippable = "auto-skip"
)

func (t *CinematicSkippable) UnmarshalText(text []byte) error {
	*t = CinematicSkippable(string(text))
	return nil
}

