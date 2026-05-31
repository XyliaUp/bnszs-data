package game

import (
	"bnszs-data/models"
)

// Summonedjobstylestandidle 模型
type Summonedjobstylestandidle struct {
	models.Record
	Job                    models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	MasterJobStyle         SummonedjobstylestandidleMasterJobStyle `bns:"master-job-style;key:true;required:true;max:0" json:"master-job-style" xml:"master-job-style,attr"`
	Index                  int32 `bns:"index;key:true;required:true;max:3" json:"index" xml:"index,attr"`
	GroupIndex             int32 `bns:"group-index;key:true;required:true;max:1" json:"group-index" xml:"group-index,attr"`
	JobStyleStandIdleShow  string `bns:"job-style-stand-idle-show;max:80" json:"job-style-stand-idle-show" xml:"job-style-stand-idle-show,attr"`
	EventTime              string `bns:"event-time;max:600000;default:25000" json:"event-time" xml:"event-time,attr"`
}

// 指定表名
func (Summonedjobstylestandidle) TableName() string {
	return "SummonedjobstylestandidleData.xml"
}

// 指定版本
func (Summonedjobstylestandidle) TableVersion() string {
	return "0.1"
}


// SummonedjobstylestandidleMasterJobStyle 枚举类型定义
type SummonedjobstylestandidleMasterJobStyle string

const (
	SummonedjobstylestandidleMasterJobStyle_BASE_1 SummonedjobstylestandidleMasterJobStyle = "base-1"
	SummonedjobstylestandidleMasterJobStyle_BASE_2 SummonedjobstylestandidleMasterJobStyle = "base-2"
	SummonedjobstylestandidleMasterJobStyle_BASE_3 SummonedjobstylestandidleMasterJobStyle = "base-3"
	SummonedjobstylestandidleMasterJobStyle_BASE_4 SummonedjobstylestandidleMasterJobStyle = "base-4"
	SummonedjobstylestandidleMasterJobStyle_BASE_5 SummonedjobstylestandidleMasterJobStyle = "base-5"
	SummonedjobstylestandidleMasterJobStyle_ADVANCED_1 SummonedjobstylestandidleMasterJobStyle = "advanced-1"
	SummonedjobstylestandidleMasterJobStyle_ADVANCED_2 SummonedjobstylestandidleMasterJobStyle = "advanced-2"
	SummonedjobstylestandidleMasterJobStyle_ADVANCED_3 SummonedjobstylestandidleMasterJobStyle = "advanced-3"
	SummonedjobstylestandidleMasterJobStyle_ADVANCED_4 SummonedjobstylestandidleMasterJobStyle = "advanced-4"
	SummonedjobstylestandidleMasterJobStyle_ADVANCED_5 SummonedjobstylestandidleMasterJobStyle = "advanced-5"
)

func (t *SummonedjobstylestandidleMasterJobStyle) UnmarshalText(text []byte) error {
	*t = SummonedjobstylestandidleMasterJobStyle(string(text))
	return nil
}

