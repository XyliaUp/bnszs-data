package game

import (
	"bnszs-data/models"
)

// DuelGrade 模型
type DuelGrade struct {
	models.Record
	Grade                  int8 `bns:"grade;key:true;required:true;min:1;max:127" json:"grade" xml:"grade,attr"`
	Score                  int32 `bns:"score;required:true" json:"score" xml:"score,attr"`
	DuelPointBonusPercent  int16 `bns:"duel-point-bonus-percent;max:32767;default:0" json:"duel-point-bonus-percent" xml:"duel-point-bonus-percent,attr"`
	Name2                  string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Icon                   models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	MediumIcon             models.Icon `bns:"medium-icon;max:32767" json:"medium-icon" xml:"medium-icon,attr"`
	SmallIcon              models.Icon `bns:"small-icon;max:32767" json:"small-icon" xml:"small-icon,attr"`
	ExtrasmallIcon         models.Icon `bns:"extrasmall-icon;max:32767" json:"extrasmall-icon" xml:"extrasmall-icon,attr"`
	GradeLevelUpMessage    string `bns:"grade-level-up-message;max:0" json:"grade-level-up-message" xml:"grade-level-up-message,attr"`
	GradeLevelDownMessage  string `bns:"grade-level-down-message;max:0" json:"grade-level-down-message" xml:"grade-level-down-message,attr"`
}

// 指定表名
func (DuelGrade) TableName() string {
	return "DuelGradeData.xml"
}

// 指定版本
func (DuelGrade) TableVersion() string {
	return "0.3"
}

