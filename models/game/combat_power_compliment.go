package game

import (
	"bnszs-data/models"
)

// CombatPowerCompliment 模型
type CombatPowerCompliment struct {
	models.Record
	Id                                  int16 `bns:"id;key:true;required:true;min:1;max:1000" json:"id" xml:"id,attr"`
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ComplimentLevel                     int8 `bns:"compliment-level;min:-128;max:127;default:0" json:"compliment-level" xml:"compliment-level,attr"`
	ComplimentStartValue                int32 `bns:"compliment-start-value;min:-2147483647;default:0" json:"compliment-start-value" xml:"compliment-start-value,attr"`
	ComplimentCharacterAppearenceFx     string `bns:"compliment-character-appearence-fx;max:256" json:"compliment-character-appearence-fx" xml:"compliment-character-appearence-fx,attr"`
	ComplimentStatwindowBadgeImagePath  string `bns:"compliment-statwindow-badge-image-path;max:256" json:"compliment-statwindow-badge-image-path" xml:"compliment-statwindow-badge-image-path,attr"`
	ComplimentDefaultDesc               string `bns:"compliment-default-desc;max:128" json:"compliment-default-desc" xml:"compliment-default-desc,attr"`
	ComplimentAdditionalDesc            string `bns:"compliment-additional-desc;max:128" json:"compliment-additional-desc" xml:"compliment-additional-desc,attr"`
}

// 指定表名
func (CombatPowerCompliment) TableName() string {
	return "CombatPowerComplimentData.xml"
}

// 指定版本
func (CombatPowerCompliment) TableVersion() string {
	return "1.0"
}

