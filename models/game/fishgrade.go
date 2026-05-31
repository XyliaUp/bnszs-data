package game

import (
	"bnszs-data/models"
)

// Fishgrade 模型
type Fishgrade struct {
	models.Record
	Id           int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name         string `bns:"name;max:0" json:"name" xml:"name,attr"`
	GradeSymbol  string `bns:"grade-symbol;required:true;max:70" json:"grade-symbol" xml:"grade-symbol,attr"`
	Grade        FishgradeGrade `bns:"grade;required:true;max:0" json:"grade" xml:"grade,attr"`
	BoundaryMin  int16 `bns:"boundary-min;required:true;max:100" json:"boundary-min" xml:"boundary-min,attr"`
	Rare         bool `bns:"rare;required:true;max:100" json:"rare" xml:"rare,attr"`
	CannotUse    bool `bns:"cannot-use;required:true;max:0" json:"cannot-use" xml:"cannot-use,attr"`
}

// 指定表名
func (Fishgrade) TableName() string {
	return "FishgradeData.xml"
}

// 指定版本
func (Fishgrade) TableVersion() string {
	return "0.5"
}


// FishgradeGrade 枚举类型定义
type FishgradeGrade string

const (
	FishgradeGrade_FISH_GRADE_1 FishgradeGrade = "fish-grade-1"
	FishgradeGrade_FISH_GRADE_2 FishgradeGrade = "fish-grade-2"
	FishgradeGrade_FISH_GRADE_3 FishgradeGrade = "fish-grade-3"
	FishgradeGrade_FISH_GRADE_4 FishgradeGrade = "fish-grade-4"
	FishgradeGrade_FISH_GRADE_5 FishgradeGrade = "fish-grade-5"
	FishgradeGrade_FISH_GRADE_6 FishgradeGrade = "fish-grade-6"
	FishgradeGrade_FISH_GRADE_7 FishgradeGrade = "fish-grade-7"
	FishgradeGrade_FISH_GRADE_8 FishgradeGrade = "fish-grade-8"
	FishgradeGrade_FISH_GRADE_9 FishgradeGrade = "fish-grade-9"
	FishgradeGrade_FISH_GRADE_10 FishgradeGrade = "fish-grade-10"
)

func (t *FishgradeGrade) UnmarshalText(text []byte) error {
	*t = FishgradeGrade(string(text))
	return nil
}

