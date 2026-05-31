package game

import (
	"bnszs-data/models"
)

// Loadingimage 模型
type Loadingimage struct {
	models.Record
	Alias            string `bns:"alias;required:true;max:128" json:"alias" xml:"alias,attr"`
	ZoneId           int32 `bns:"zone-id;min:-2147483647;max:30000;default:0" json:"zone-id" xml:"zone-id,attr"`
	ZoneAttraction   string `bns:"zone-attraction;max:0" json:"zone-attraction" xml:"zone-attraction,attr"`
	LevelMin         int8 `bns:"level-min;min:1;max:100;default:1" json:"level-min" xml:"level-min,attr"`
	LevelMax         int8 `bns:"level-max;min:1;max:100;default:100" json:"level-max" xml:"level-max,attr"`
	Job              models.JobSeq `bns:"job;max:0;default:job-none" json:"job" xml:"job,attr"`
	BackGround       string `bns:"back-ground;max:128" json:"back-ground" xml:"back-ground,attr"`
	CountBackGround  int8 `bns:"count-back-ground;min:-128;max:127;default:1" json:"count-back-ground" xml:"count-back-ground,attr"`
	Editable         bool `bns:"editable;max:0;default:y" json:"editable" xml:"editable,attr"`
	GuideTextRef     string `bns:"guide-text-ref;max:128" json:"guide-text-ref" xml:"guide-text-ref,attr"`
	GuideTextCount   int16 `bns:"guide-text-count;min:-32768;max:30000;default:0" json:"guide-text-count" xml:"guide-text-count,attr"`
}

// 指定表名
func (Loadingimage) TableName() string {
	return "LoadingimageData.xml"
}

// 指定版本
func (Loadingimage) TableVersion() string {
	return "0.9"
}

