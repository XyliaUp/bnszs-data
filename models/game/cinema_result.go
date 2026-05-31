package game

import (
	"bnszs-data/models"
)

// CinemaResult 模型
type CinemaResult struct {
	models.Record
	Race               models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex                models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	Success            bool `bns:"success;key:true;required:true;max:0" json:"success" xml:"success,attr"`
	GameMode           CinemaResultGameMode `bns:"game-mode;key:true;required:true;max:0" json:"game-mode" xml:"game-mode,attr"`
	ResultCinematic    string `bns:"result-cinematic;max:0" json:"result-cinematic" xml:"result-cinematic,attr"`
	PanelName          string `bns:"panel-name;max:128" json:"panel-name" xml:"panel-name,attr"`
	LevelSeqEventName  string `bns:"level-seq-event-name;max:128" json:"level-seq-event-name" xml:"level-seq-event-name,attr"`
}

// 指定表名
func (CinemaResult) TableName() string {
	return "CinemaResultData.xml"
}

// 指定版本
func (CinemaResult) TableVersion() string {
	return "1.2"
}


// CinemaResultGameMode 枚举类型定义
type CinemaResultGameMode string

const (
	CinemaResultGameMode_NONE CinemaResultGameMode = "none"
	CinemaResultGameMode_NAHANDO CinemaResultGameMode = "nahando"
	CinemaResultGameMode_HYPER_MOVE_CONTEST CinemaResultGameMode = "hyper-move-contest"
)

func (t *CinemaResultGameMode) UnmarshalText(text []byte) error {
	*t = CinemaResultGameMode(string(text))
	return nil
}

