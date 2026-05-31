package game

import (
	"bnszs-data/models"
)

// Faction 模型
type Faction struct {
	models.Record
	Id                        int8 `bns:"id;key:true;required:true;max:100" json:"id" xml:"id,attr"`
	Alias                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	HostileFaction            string `bns:"hostile-faction;max:0" json:"hostile-faction" xml:"hostile-faction,attr"`
	Category                  FactionCategory `bns:"category;max:0;default:gang" json:"category" xml:"category,attr"`
	Name2                     string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	TagName                   string `bns:"tag-name;max:0" json:"tag-name" xml:"tag-name,attr"`
	Icon                      models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	ActivatedIcon             models.Icon `bns:"activated-icon;max:32767" json:"activated-icon" xml:"activated-icon,attr"`
	ActivatedDesc             string `bns:"activated-desc;max:0" json:"activated-desc" xml:"activated-desc,attr"`
	LevelUpShow               string `bns:"level-up-show;max:256" json:"level-up-show" xml:"level-up-show,attr"`
	Text                      string `bns:"text;max:0" json:"text" xml:"text,attr"`
	JoinConfirmMsg            string `bns:"join-confirm-msg;max:0" json:"join-confirm-msg" xml:"join-confirm-msg,attr"`
	JoinConfirmInput          string `bns:"join-confirm-input;max:0" json:"join-confirm-input" xml:"join-confirm-input,attr"`
	TransferConfirmMsg        string `bns:"transfer-confirm-msg;max:0" json:"transfer-confirm-msg" xml:"transfer-confirm-msg,attr"`
	TransferConfirmInput      string `bns:"transfer-confirm-input;max:0" json:"transfer-confirm-input" xml:"transfer-confirm-input,attr"`
	GradeName                 string `bns:"grade-name;max:0" json:"grade-name" xml:"grade-name,attr"`
	GradeImage                string `bns:"grade-image;max:0" json:"grade-image" xml:"grade-image,attr"`
	GradeType                 int8 `bns:"grade-type;max:100;default:0" json:"grade-type" xml:"grade-type,attr"`
	GradeIcon                 models.Icon `bns:"grade-icon;max:32767" json:"grade-icon" xml:"grade-icon,attr"`
	GradeTooltip              string `bns:"grade-tooltip;max:0" json:"grade-tooltip" xml:"grade-tooltip,attr"`
	HideName                  string `bns:"hide-name;max:0" json:"hide-name" xml:"hide-name,attr"`
	HideSummonedName          string `bns:"hide-summoned-name;max:0" json:"hide-summoned-name" xml:"hide-summoned-name,attr"`
	GuildBattleFieldTeleport  string `bns:"guild-battle-field-teleport;max:0" json:"guild-battle-field-teleport" xml:"guild-battle-field-teleport,attr"`
}

// 指定表名
func (Faction) TableName() string {
	return "FactionData.xml"
}

// 指定版本
func (Faction) TableVersion() string {
	return "0.20"
}


// FactionCategory 枚举类型定义
type FactionCategory string

const (
	FactionCategory_GANG FactionCategory = "gang"
	FactionCategory_MAIN FactionCategory = "main"
	FactionCategory_SECOND FactionCategory = "second"
)

func (t *FactionCategory) UnmarshalText(text []byte) error {
	*t = FactionCategory(string(text))
	return nil
}

