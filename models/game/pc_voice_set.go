package game

import (
	"bnszs-data/models"
)

// PcVoiceSet 模型
type PcVoiceSet struct {
	models.Record
	Id                    int8 `bns:"id;key:true;required:true;min:-128;max:127" json:"id" xml:"id,attr"`
	Job                   models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Stance                models.StanceSeq `bns:"stance;key:true;required:true;max:0" json:"stance" xml:"stance,attr"`
	VoiceSetName          string `bns:"voice-set-name;required:true;max:256" json:"voice-set-name" xml:"voice-set-name,attr"`
	SampleSoundName       []string `bns:"sample-sound-name;repeat:6;max:256" json:"sample-sound-name" xml:"sample-sound-name,attr"`
	Type1SampleSoundName  string `bns:"type1-sample-sound-name;max:256" json:"type1-sample-sound-name" xml:"type1-sample-sound-name,attr"`
	Type2SampleSoundName  string `bns:"type2-sample-sound-name;max:256" json:"type2-sample-sound-name" xml:"type2-sample-sound-name,attr"`
	Type3SampleSoundName  string `bns:"type3-sample-sound-name;max:256" json:"type3-sample-sound-name" xml:"type3-sample-sound-name,attr"`
}

// 指定表名
func (PcVoiceSet) TableName() string {
	return "PcVoiceSetData.xml"
}

// 指定版本
func (PcVoiceSet) TableVersion() string {
	return "0.5"
}

