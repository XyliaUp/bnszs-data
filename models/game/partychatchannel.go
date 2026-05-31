package game

import (
	"bnszs-data/models"
)

// Partychatchannel 模型
type Partychatchannel struct {
	models.Record
	Id                           int16 `bns:"id;key:true;required:true;min:-32768;max:10000" json:"id" xml:"id,attr"`
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Chnnelid                     PartychatchannelChnnelid `bns:"chnnelid;required:true;max:0" json:"chnnelid" xml:"chnnelid,attr"`
	Name                         string `bns:"name;required:true;max:0" json:"name" xml:"name,attr"`
	NamePartyNumber              string `bns:"name-party-number;max:0" json:"name-party-number" xml:"name-party-number,attr"`
	District                     string `bns:"district;max:0" json:"district" xml:"district,attr"`
	MapGroup1                    string `bns:"map-group-1;max:0" json:"map-group-1" xml:"map-group-1,attr"`
	ArrangeType                  PartychatchannelArrangeType `bns:"arrange-type;max:0;default:district" json:"arrange-type" xml:"arrange-type,attr"`
	GroupName                    string `bns:"group-name;max:0" json:"group-name" xml:"group-name,attr"`
	Grade                        int8 `bns:"grade;min:-128;max:6;default:0" json:"grade" xml:"grade,attr"`
	AutoRecruittime              int16 `bns:"auto-recruittime;min:10;max:360;default:10" json:"auto-recruittime" xml:"auto-recruittime,attr"`
	UseTeamType                  bool `bns:"use-team-type;max:0;default:n" json:"use-team-type" xml:"use-team-type,attr"`
	UseDifficultyType            []bool `bns:"use-difficulty-type;repeat:3;max:0;default:n" json:"use-difficulty-type" xml:"use-difficulty-type,attr"`
	Interdungeon                 string `bns:"interdungeon;max:0" json:"interdungeon" xml:"interdungeon,attr"`
	PartyMatch                   string `bns:"party-match;max:0" json:"party-match" xml:"party-match,attr"`
	Teleport                     string `bns:"teleport;max:0" json:"teleport" xml:"teleport,attr"`
	Dungeon                      string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
	PartychatchannelNormal       PartychatchannelNormal `bns:"normal" json:"normal" xml:"normal"`
	PartychatchannelMainFaction  PartychatchannelMainFaction `bns:"main-faction" json:"main-faction" xml:"main-faction"`
}

// 指定表名
func (Partychatchannel) TableName() string {
	return "PartychatchannelData.xml"
}

// 指定版本
func (Partychatchannel) TableVersion() string {
	return "1.0"
}


// PartychatchannelChnnelid 枚举类型定义
type PartychatchannelChnnelid string

const (
	PartychatchannelChnnelid_NONE PartychatchannelChnnelid = "none"
	PartychatchannelChnnelid_1 PartychatchannelChnnelid = "1"
	PartychatchannelChnnelid_2 PartychatchannelChnnelid = "2"
	PartychatchannelChnnelid_3 PartychatchannelChnnelid = "3"
	PartychatchannelChnnelid_4 PartychatchannelChnnelid = "4"
	PartychatchannelChnnelid_5 PartychatchannelChnnelid = "5"
	PartychatchannelChnnelid_6 PartychatchannelChnnelid = "6"
)

func (t *PartychatchannelChnnelid) UnmarshalText(text []byte) error {
	*t = PartychatchannelChnnelid(string(text))
	return nil
}


// PartychatchannelArrangeType 枚举类型定义
type PartychatchannelArrangeType string

const (
	PartychatchannelArrangeType_DISTRICT PartychatchannelArrangeType = "district"
	PartychatchannelArrangeType_GROUP_NAME PartychatchannelArrangeType = "group-name"
)

func (t *PartychatchannelArrangeType) UnmarshalText(text []byte) error {
	*t = PartychatchannelArrangeType(string(text))
	return nil
}


// PartychatchannelNormal 子结构
type PartychatchannelNormal struct {
}

// PartychatchannelMainFaction 子结构
type PartychatchannelMainFaction struct {
	Faction1PartyMatch  string `bns:"faction-1-party-match;max:0" json:"faction-1-party-match" xml:"faction-1-party-match,attr"`
	Faction2PartyMatch  string `bns:"faction-2-party-match;max:0" json:"faction-2-party-match" xml:"faction-2-party-match,attr"`
}
