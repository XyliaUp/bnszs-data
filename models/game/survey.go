package game

import (
	"bnszs-data/models"
)

// Survey 模型
type Survey struct {
	models.Record
	Id                       int32 `bns:"id;key:true;required:true;min:1;max:30" json:"id" xml:"id,attr"`
	SurveyQuestion           string `bns:"survey-question;required:true;max:0" json:"survey-question" xml:"survey-question,attr"`
	Job                      models.JobSeq `bns:"job;max:0;default:job-none" json:"job" xml:"job,attr"`
	Race                     models.RaceSeq `bns:"race;max:0;default:race-none" json:"race" xml:"race,attr"`
	Level                    int32 `bns:"level;min:-2147483647;default:0" json:"level" xml:"level,attr"`
	CompletedQuest           string `bns:"completed-quest;max:0" json:"completed-quest" xml:"completed-quest,attr"`
	StartYear                int16 `bns:"start-year;min:-32768;max:32767;default:0" json:"start-year" xml:"start-year,attr"`
	StartMonth               int8 `bns:"start-month;min:-128;max:127;default:0" json:"start-month" xml:"start-month,attr"`
	StartDay                 int8 `bns:"start-day;min:-128;max:127;default:0" json:"start-day" xml:"start-day,attr"`
	StartHour                int8 `bns:"start-hour;min:-128;max:127;default:-1" json:"start-hour" xml:"start-hour,attr"`
	EndYear                  int16 `bns:"end-year;min:-32768;max:32767;default:0" json:"end-year" xml:"end-year,attr"`
	EndMonth                 int8 `bns:"end-month;min:-128;max:127;default:0" json:"end-month" xml:"end-month,attr"`
	EndDay                   int8 `bns:"end-day;min:-128;max:127;default:0" json:"end-day" xml:"end-day,attr"`
	EndHour                  int8 `bns:"end-hour;min:-128;max:127;default:-1" json:"end-hour" xml:"end-hour,attr"`
	NeedItem                 string `bns:"need-item;max:0" json:"need-item" xml:"need-item,attr"`
	FixedRewardItem          []string `bns:"fixed-reward-item;repeat:4;max:0" json:"fixed-reward-item" xml:"fixed-reward-item,attr"`
	FixedRewardItemCount     []int8 `bns:"fixed-reward-item-count;repeat:4;min:-128;max:127;default:1" json:"fixed-reward-item-count" xml:"fixed-reward-item-count,attr"`
	OptionalRewardItem       []string `bns:"optional-reward-item;repeat:4;max:0" json:"optional-reward-item" xml:"optional-reward-item,attr"`
	OptionalRewardItemCount  []int8 `bns:"optional-reward-item-count;repeat:4;min:-128;max:127;default:1" json:"optional-reward-item-count" xml:"optional-reward-item-count,attr"`
}

// 指定表名
func (Survey) TableName() string {
	return "SurveyData.xml"
}

// 指定版本
func (Survey) TableVersion() string {
	return "0.6"
}

