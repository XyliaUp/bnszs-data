package game

import (
	"bnszs-data/models"
)

// Contentsjournal2noti 模型
type Contentsjournal2noti struct {
	models.Record
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Description          string `bns:"description;max:0" json:"description" xml:"description,attr"`
	NotiQuestId          string `bns:"noti-quest-id;max:0" json:"noti-quest-id" xml:"noti-quest-id,attr"`
	NotiLevel            int8 `bns:"noti-level;min:1;max:127;default:1" json:"noti-level" xml:"noti-level,attr"`
	NotiMasteryLevel     int8 `bns:"noti-mastery-level;max:200;default:0" json:"noti-mastery-level" xml:"noti-mastery-level,attr"`
	Cave                 string `bns:"cave;max:0" json:"cave" xml:"cave,attr"`
	Dungeon              string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
	RaidDungeon          string `bns:"raid-dungeon;max:0" json:"raid-dungeon" xml:"raid-dungeon,attr"`
	BossChallenge        string `bns:"boss-challenge;max:0" json:"boss-challenge" xml:"boss-challenge,attr"`
	DuelBotChallenge     string `bns:"duel-bot-challenge;max:0" json:"duel-bot-challenge" xml:"duel-bot-challenge,attr"`
	DuelBotTrainingRoom  string `bns:"duel-bot-training-room;max:0" json:"duel-bot-training-room" xml:"duel-bot-training-room,attr"`
	TendencyField        string `bns:"tendency-field;max:0" json:"tendency-field" xml:"tendency-field,attr"`
	Event                bool `bns:"event;max:0;default:n" json:"event" xml:"event,attr"`
	SimpleField          string `bns:"simple-field;max:0" json:"simple-field" xml:"simple-field,attr"`
	ClassicFieldZone     string `bns:"classic-field-zone;max:0" json:"classic-field-zone" xml:"classic-field-zone,attr"`
}

// 指定表名
func (Contentsjournal2noti) TableName() string {
	return "Contentsjournal2notiData.xml"
}

// 指定版本
func (Contentsjournal2noti) TableVersion() string {
	return "0.2"
}

