package game

import (
	"bnszs-data/models"
)

// TreasureBoardSeason 模型
type TreasureBoardSeason struct {
	models.Record
	Id                     int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	SeasonEnable           bool `bns:"season-enable;max:0;default:n" json:"season-enable" xml:"season-enable,attr"`
	TreasureBoardPage      []string `bns:"treasure-board-page;repeat:10;max:0" json:"treasure-board-page" xml:"treasure-board-page,attr"`
	SeasonRewardItem       string `bns:"season-reward-item;max:0" json:"season-reward-item" xml:"season-reward-item,attr"`
	SeasonRewardItemCount  int16 `bns:"season-reward-item-count;min:1;max:9999;default:1" json:"season-reward-item-count" xml:"season-reward-item-count,attr"`
	SeasonName             string `bns:"season-name;max:0" json:"season-name" xml:"season-name,attr"`
	SeasonEndTime          string `bns:"season-end-time;max:0" json:"season-end-time" xml:"season-end-time,attr"`
	SeasonBoardSymbolOn    string `bns:"season-board-symbol-on;max:70" json:"season-board-symbol-on" xml:"season-board-symbol-on,attr"`
	SeasonBoardSymbolOff   string `bns:"season-board-symbol-off;max:70" json:"season-board-symbol-off" xml:"season-board-symbol-off,attr"`
}

// 指定表名
func (TreasureBoardSeason) TableName() string {
	return "TreasureBoardSeasonData.xml"
}

// 指定版本
func (TreasureBoardSeason) TableVersion() string {
	return "0.2"
}

