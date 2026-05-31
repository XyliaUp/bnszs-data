package game

import (
	"bnszs-data/models"
)

// Jobstylestandidle 模型
type Jobstylestandidle struct {
	models.Record
	Job                    models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	JobStyle               JobstylestandidleJobStyle `bns:"job-style;key:true;required:true;max:0" json:"job-style" xml:"job-style,attr"`
	Index                  int32 `bns:"index;key:true;required:true;max:3" json:"index" xml:"index,attr"`
	GroupIndex             int32 `bns:"group-index;key:true;required:true;max:1" json:"group-index" xml:"group-index,attr"`
	JobStyleStandIdleShow  string `bns:"job-style-stand-idle-show;max:256" json:"job-style-stand-idle-show" xml:"job-style-stand-idle-show,attr"`
	EventTime              int32 `bns:"event-time;max:600000;default:25000" json:"event-time" xml:"event-time,attr"`
}

// 指定表名
func (Jobstylestandidle) TableName() string {
	return "JobstylestandidleData.xml"
}

// 指定版本
func (Jobstylestandidle) TableVersion() string {
	return "0.7"
}


// JobstylestandidleJobStyle 枚举类型定义
type JobstylestandidleJobStyle string

const (
	JobstylestandidleJobStyle_BASE_1 JobstylestandidleJobStyle = "base-1"
	JobstylestandidleJobStyle_BASE_2 JobstylestandidleJobStyle = "base-2"
	JobstylestandidleJobStyle_BASE_3 JobstylestandidleJobStyle = "base-3"
	JobstylestandidleJobStyle_BASE_4 JobstylestandidleJobStyle = "base-4"
	JobstylestandidleJobStyle_BASE_5 JobstylestandidleJobStyle = "base-5"
	JobstylestandidleJobStyle_ADVANCED_1 JobstylestandidleJobStyle = "advanced-1"
	JobstylestandidleJobStyle_ADVANCED_2 JobstylestandidleJobStyle = "advanced-2"
	JobstylestandidleJobStyle_ADVANCED_3 JobstylestandidleJobStyle = "advanced-3"
	JobstylestandidleJobStyle_ADVANCED_4 JobstylestandidleJobStyle = "advanced-4"
	JobstylestandidleJobStyle_ADVANCED_5 JobstylestandidleJobStyle = "advanced-5"
)

func (t *JobstylestandidleJobStyle) UnmarshalText(text []byte) error {
	*t = JobstylestandidleJobStyle(string(text))
	return nil
}

