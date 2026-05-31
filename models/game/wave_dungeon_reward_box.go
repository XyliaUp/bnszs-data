package game

import (
	"bnszs-data/models"
)

// WaveDungeonRewardBox 模型
type WaveDungeonRewardBox struct {
	models.Record
	Id              int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	DifficultyType  WaveDungeonRewardBoxDifficultyType `bns:"difficulty-type;key:true;required:true;max:0" json:"difficulty-type" xml:"difficulty-type,attr"`
	GoldBox         string `bns:"gold-box;required:true;max:0" json:"gold-box" xml:"gold-box,attr"`
	SilverBox       string `bns:"silver-box;required:true;max:0" json:"silver-box" xml:"silver-box,attr"`
	BronzeBox       string `bns:"bronze-box;required:true;max:0" json:"bronze-box" xml:"bronze-box,attr"`
}

// 指定表名
func (WaveDungeonRewardBox) TableName() string {
	return "WaveDungeonRewardBoxData.xml"
}

// 指定版本
func (WaveDungeonRewardBox) TableVersion() string {
	return "1.0"
}


// WaveDungeonRewardBoxDifficultyType 枚举类型定义
type WaveDungeonRewardBoxDifficultyType string

const (
	WaveDungeonRewardBoxDifficultyType_NONE WaveDungeonRewardBoxDifficultyType = "none"
	WaveDungeonRewardBoxDifficultyType_EASY WaveDungeonRewardBoxDifficultyType = "easy"
	WaveDungeonRewardBoxDifficultyType_NORMAL WaveDungeonRewardBoxDifficultyType = "normal"
	WaveDungeonRewardBoxDifficultyType_HARD WaveDungeonRewardBoxDifficultyType = "hard"
)

func (t *WaveDungeonRewardBoxDifficultyType) UnmarshalText(text []byte) error {
	*t = WaveDungeonRewardBoxDifficultyType(string(text))
	return nil
}

