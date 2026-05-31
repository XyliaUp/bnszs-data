package game

import (
	"bnszs-data/models"
)

// Contentsjournal 模型
type Contentsjournal struct {
	models.Record
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Cave                 string `bns:"cave;max:0" json:"cave" xml:"cave,attr"`
	Dungeon              string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
	DungeonSolo          string `bns:"dungeon-solo;max:0" json:"dungeon-solo" xml:"dungeon-solo,attr"`
	RaidDungeon          string `bns:"raid-dungeon;max:0" json:"raid-dungeon" xml:"raid-dungeon,attr"`
	SealedDungeonModify  string `bns:"sealed-dungeon-modify;max:0" json:"sealed-dungeon-modify" xml:"sealed-dungeon-modify,attr"`
	BossChallenge        string `bns:"boss-challenge;max:0" json:"boss-challenge" xml:"boss-challenge,attr"`
	DuelBotChallenge     string `bns:"duel-bot-challenge;max:0" json:"duel-bot-challenge" xml:"duel-bot-challenge,attr"`
	DuelBotTrainingRoom  string `bns:"duel-bot-training-room;max:0" json:"duel-bot-training-room" xml:"duel-bot-training-room,attr"`
	TendencyField        string `bns:"tendency-field;max:0" json:"tendency-field" xml:"tendency-field,attr"`
	SimpleField          string `bns:"simple-field;max:0" json:"simple-field" xml:"simple-field,attr"`
	ClassicFieldZone     string `bns:"classic-field-zone;max:0" json:"classic-field-zone" xml:"classic-field-zone,attr"`
	TimeLimitFieldZone   string `bns:"time-limit-field-zone;max:0" json:"time-limit-field-zone" xml:"time-limit-field-zone,attr"`
	Teleport             string `bns:"teleport;max:0" json:"teleport" xml:"teleport,attr"`
	SortNo               int8 `bns:"sort-no;min:-128;max:127;default:0" json:"sort-no" xml:"sort-no,attr"`
	Event                bool `bns:"event;max:0;default:n" json:"event" xml:"event,attr"`
}

// 指定表名
func (Contentsjournal) TableName() string {
	return "ContentsjournalData.xml"
}

// 指定版本
func (Contentsjournal) TableVersion() string {
	return "0.10"
}

