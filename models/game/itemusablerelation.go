package game

import (
	"bnszs-data/models"
)

// Itemusablerelation 模型
type Itemusablerelation struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	AttractionGroup   string `bns:"attraction-group;required:true;max:0" json:"attraction-group" xml:"attraction-group,attr"`
	All               bool `bns:"all;max:0;default:n" json:"all" xml:"all,attr"`
	Default           bool `bns:"default;max:0;default:n" json:"default" xml:"default,attr"`
	Duel              bool `bns:"duel;max:0;default:n" json:"duel" xml:"duel,attr"`
	Unusable          bool `bns:"unusable;max:0;default:n" json:"unusable" xml:"unusable,attr"`
	Jeryoungrim       bool `bns:"jeryoungrim;max:0;default:n" json:"jeryoungrim" xml:"jeryoungrim,attr"`
	Deasamak          bool `bns:"deasamak;max:0;default:n" json:"deasamak" xml:"deasamak,attr"`
	Suwal             bool `bns:"suwal;max:0;default:n" json:"suwal" xml:"suwal,attr"`
	Beakchung         bool `bns:"beakchung;max:0;default:n" json:"beakchung" xml:"beakchung,attr"`
	Gunwon            bool `bns:"gunwon;max:0;default:n" json:"gunwon" xml:"gunwon,attr"`
	Epichigh          bool `bns:"epichigh;max:0;default:n" json:"epichigh" xml:"epichigh,attr"`
	Pacheonseongdo    bool `bns:"pacheonseongdo;max:0;default:n" json:"pacheonseongdo" xml:"pacheonseongdo,attr"`
	Musin115          bool `bns:"musin1-15;max:0;default:n" json:"musin1-15" xml:"musin1-15,attr"`
	CaveDungeon       bool `bns:"cave-dungeon;max:0;default:n" json:"cave-dungeon" xml:"cave-dungeon,attr"`
	Potion            bool `bns:"potion;max:0;default:n" json:"potion" xml:"potion,attr"`
	Talisman          bool `bns:"talisman;max:0;default:n" json:"talisman" xml:"talisman,attr"`
	Techeonwangreung  bool `bns:"techeonwangreung;max:0;default:n" json:"techeonwangreung" xml:"techeonwangreung,attr"`
	Event1            bool `bns:"event1;max:0;default:n" json:"event1" xml:"event1,attr"`
	Event2            bool `bns:"event2;max:0;default:n" json:"event2" xml:"event2,attr"`
	SpecialPotion     bool `bns:"special-potion;max:0;default:n" json:"special-potion" xml:"special-potion,attr"`
}

// 指定表名
func (Itemusablerelation) TableName() string {
	return "ItemusablerelationData.xml"
}

// 指定版本
func (Itemusablerelation) TableVersion() string {
	return "0.5"
}

