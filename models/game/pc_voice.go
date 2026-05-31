package game

import (
	"bnszs-data/models"
)

// PcVoice 模型
type PcVoice struct {
	models.Record
	Id            int8 `bns:"id;key:true;required:true;min:-128;max:127" json:"id" xml:"id,attr"`
	Sex           models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	PcVoiceSetId  int8 `bns:"pc-voice-set-id;required:true;min:-128;max:127" json:"pc-voice-set-id" xml:"pc-voice-set-id,attr"`
	UsableRace    models.RaceSeq `bns:"usable-race;repeat:4;max:0;default:race-none" json:"usable-race" xml:"usable-race,attr"`
	DefaultRace   models.RaceSeq `bns:"default-race;repeat:4;max:0;default:race-none" json:"default-race" xml:"default-race,attr"`
	Name          string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Desc          string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
}

// 指定表名
func (PcVoice) TableName() string {
	return "PcVoiceData.xml"
}

// 指定版本
func (PcVoice) TableVersion() string {
	return "0.3"
}

