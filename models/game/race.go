package game

import (
	"bnszs-data/models"
)

// Race 模型
type Race struct {
	models.Record
	Race                                models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Name2                               string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	LobbyRaceImageset                   string `bns:"lobby-race-imageset;max:256" json:"lobby-race-imageset" xml:"lobby-race-imageset,attr"`
	CharacterInfoRaceImageset           string `bns:"character-info-race-imageset;max:256" json:"character-info-race-imageset" xml:"character-info-race-imageset,attr"`
	Desc                                string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	MaleCustomizeZoomcameraAddHeight    int8 `bns:"male-customize-zoomcamera-add-height;min:-128;max:127;default:0" json:"male-customize-zoomcamera-add-height" xml:"male-customize-zoomcamera-add-height,attr"`
	FemaleCustomizeZoomcameraAddHeight  int8 `bns:"female-customize-zoomcamera-add-height;min:-128;max:127;default:0" json:"female-customize-zoomcamera-add-height" xml:"female-customize-zoomcamera-add-height,attr"`
	LobbyRaceBgm                        string `bns:"lobby-race-bgm;max:256" json:"lobby-race-bgm" xml:"lobby-race-bgm,attr"`
}

// 指定表名
func (Race) TableName() string {
	return "RaceData.xml"
}

// 指定版本
func (Race) TableVersion() string {
	return "0.9"
}

