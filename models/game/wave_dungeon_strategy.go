package game

import (
	"bnszs-data/models"
)

// WaveDungeonStrategy 模型
type WaveDungeonStrategy struct {
	models.Record
	Id                       int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Dungeon                  string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
	RequiredMasteryLevel     int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredQuest            string `bns:"required-quest;max:0" json:"required-quest" xml:"required-quest,attr"`
	RequiredAchievementId    int16 `bns:"required-achievement-id;max:32767;default:0" json:"required-achievement-id" xml:"required-achievement-id,attr"`
	RequiredAchievementStep  int16 `bns:"required-achievement-step;max:32767;default:0" json:"required-achievement-step" xml:"required-achievement-step,attr"`
	ConditionEvent           string `bns:"condition-event;max:0" json:"condition-event" xml:"condition-event,attr"`
	Name                     string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Image                    models.Icon `bns:"image;max:32767" json:"image" xml:"image,attr"`
	AbilityText              string `bns:"ability-text;max:0" json:"ability-text" xml:"ability-text,attr"`
	Desc                     string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	IngameIconTexture        string `bns:"ingame-icon-texture;max:0" json:"ingame-icon-texture" xml:"ingame-icon-texture,attr"`
	IngameIconIndex          int16 `bns:"ingame-icon-index;min:-32768;max:32767;default:0" json:"ingame-icon-index" xml:"ingame-icon-index,attr"`
	IngameIconTooltip        string `bns:"ingame-icon-tooltip;max:0" json:"ingame-icon-tooltip" xml:"ingame-icon-tooltip,attr"`
}

// 指定表名
func (WaveDungeonStrategy) TableName() string {
	return "WaveDungeonStrategyData.xml"
}

// 指定版本
func (WaveDungeonStrategy) TableVersion() string {
	return "2.1"
}

