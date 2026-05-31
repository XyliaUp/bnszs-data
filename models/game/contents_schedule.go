package game

import (
	"bnszs-data/models"
)

// ContentsSchedule 模型
type ContentsSchedule struct {
	models.Record
	Id                              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	StartTime                       string `bns:"start-time;required:true;max:0" json:"start-time" xml:"start-time,attr"`
	EndTime                         string `bns:"end-time;required:true;max:0" json:"end-time" xml:"end-time,attr"`
	ContentsScheduleRandomStore1    ContentsScheduleRandomStore1 `bns:"random-store-1" json:"random-store-1" xml:"random-store-1"`
	ContentsScheduleRandomStore2    ContentsScheduleRandomStore2 `bns:"random-store-2" json:"random-store-2" xml:"random-store-2"`
	ContentsScheduleTreasureBoard   ContentsScheduleTreasureBoard `bns:"treasure-board" json:"treasure-board" xml:"treasure-board"`
	ContentsScheduleUnlocatedStore  ContentsScheduleUnlocatedStore `bns:"unlocated-store" json:"unlocated-store" xml:"unlocated-store"`
}

// 指定表名
func (ContentsSchedule) TableName() string {
	return "ContentsScheduleData.xml"
}

// 指定版本
func (ContentsSchedule) TableVersion() string {
	return "1.0"
}


// ContentsScheduleRandomStore1 子结构
type ContentsScheduleRandomStore1 struct {
}

// ContentsScheduleRandomStore2 子结构
type ContentsScheduleRandomStore2 struct {
}

// ContentsScheduleTreasureBoard 子结构
type ContentsScheduleTreasureBoard struct {
}

// ContentsScheduleUnlocatedStore 子结构
type ContentsScheduleUnlocatedStore struct {
	UnlocatedStore  string `bns:"unlocated-store;required:true;max:0" json:"unlocated-store" xml:"unlocated-store,attr"`
}
