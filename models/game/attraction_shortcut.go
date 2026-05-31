package game

import (
	"bnszs-data/models"
)

// AttractionShortcut 模型
type AttractionShortcut struct {
	models.Record
	Id                                  int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	AttractionShortcutDungeon           AttractionShortcutDungeon `bns:"dungeon" json:"dungeon" xml:"dungeon"`
	AttractionShortcutTimeLimitField    AttractionShortcutTimeLimitField `bns:"time-limit-field" json:"time-limit-field" xml:"time-limit-field"`
	AttractionShortcutRaid              AttractionShortcutRaid `bns:"raid" json:"raid" xml:"raid"`
	AttractionShortcutDuelNpcChallenge  AttractionShortcutDuelNpcChallenge `bns:"duel-npc-challenge" json:"duel-npc-challenge" xml:"duel-npc-challenge"`
}

// 指定表名
func (AttractionShortcut) TableName() string {
	return "AttractionShortcutData.xml"
}

// 指定版本
func (AttractionShortcut) TableVersion() string {
	return "2.0"
}


// AttractionShortcutDungeon 子结构
type AttractionShortcutDungeon struct {
	Dungeon  string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
}

// AttractionShortcutTimeLimitField 子结构
type AttractionShortcutTimeLimitField struct {
	TimeLimitFieldZone  string `bns:"time-limit-field-zone;max:0" json:"time-limit-field-zone" xml:"time-limit-field-zone,attr"`
}

// AttractionShortcutRaid 子结构
type AttractionShortcutRaid struct {
	Arenaportal  string `bns:"arenaportal;max:0" json:"arenaportal" xml:"arenaportal,attr"`
}

// AttractionShortcutDuelNpcChallenge 子结构
type AttractionShortcutDuelNpcChallenge struct {
	DuelNpcChallenge  string `bns:"duel-npc-challenge;max:0" json:"duel-npc-challenge" xml:"duel-npc-challenge,attr"`
}
