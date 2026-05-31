package game

import (
	"bnszs-data/models"
)

// DuelBot 模型
type DuelBot struct {
	models.Record
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Race                models.RaceSeq `bns:"race;max:0;default:race-none" json:"race" xml:"race,attr"`
	Sex                 models.SexSeq `bns:"sex;max:0;default:sex-none" json:"sex" xml:"sex,attr"`
	Job                 models.JobSeq `bns:"job;max:0;default:job-none" json:"job" xml:"job,attr"`
	Level               int8 `bns:"level;required:true;min:1;max:70" json:"level" xml:"level,attr"`
	MasteryLevel        int8 `bns:"mastery-level;required:true;max:50" json:"mastery-level" xml:"mastery-level,attr"`
	Faction             string `bns:"faction;max:0" json:"faction" xml:"faction,attr"`
	Speed               models.Velocity `bns:"speed;required:true;max:8000" json:"speed" xml:"speed,attr"`
	Radius              models.Distance `bns:"radius;max:5000;default:0" json:"radius" xml:"radius,attr"`
	Scale               int16 `bns:"scale;max:10000;default:1000" json:"scale" xml:"scale,attr"`
	Name2               string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Appearance          string `bns:"appearance;max:0" json:"appearance" xml:"appearance,attr"`
	Animset             string `bns:"animset;max:128" json:"animset" xml:"animset,attr"`
	SummonedName2       string `bns:"summoned-name2;max:0" json:"summoned-name2" xml:"summoned-name2,attr"`
	SummonedAppearance  string `bns:"summoned-appearance;max:0" json:"summoned-appearance" xml:"summoned-appearance,attr"`
	SummonedAnimset     string `bns:"summoned-animset;max:128" json:"summoned-animset" xml:"summoned-animset,attr"`
}

// 指定表名
func (DuelBot) TableName() string {
	return "DuelBotData.xml"
}

// 指定版本
func (DuelBot) TableVersion() string {
	return "2.0"
}

