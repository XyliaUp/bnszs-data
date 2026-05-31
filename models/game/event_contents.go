package game

import (
	"bnszs-data/models"
)

// EventContents 模型
type EventContents struct {
	models.Record
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher    EventContentsPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	ZoneId       int32 `bns:"zone-id;min:-2147483647;max:30000;default:0" json:"zone-id" xml:"zone-id,attr"`
	StartYear    int16 `bns:"start-year;max:32767;default:0" json:"start-year" xml:"start-year,attr"`
	StartMonth   int8 `bns:"start-month;max:12;default:0" json:"start-month" xml:"start-month,attr"`
	StartDay     int8 `bns:"start-day;max:31;default:0" json:"start-day" xml:"start-day,attr"`
	StartHour    int8 `bns:"start-hour;min:-1;max:23;default:-1" json:"start-hour" xml:"start-hour,attr"`
	EndYear      int16 `bns:"end-year;max:32767;default:0" json:"end-year" xml:"end-year,attr"`
	EndMonth     int8 `bns:"end-month;max:12;default:0" json:"end-month" xml:"end-month,attr"`
	EndDay       int8 `bns:"end-day;max:31;default:0" json:"end-day" xml:"end-day,attr"`
	EndHour      int8 `bns:"end-hour;min:-1;max:24;default:-1" json:"end-hour" xml:"end-hour,attr"`
	SubLevelRef  string `bns:"sub-level-ref;max:80" json:"sub-level-ref" xml:"sub-level-ref,attr"`
}

// 指定表名
func (EventContents) TableName() string {
	return "EventContentsData.xml"
}

// 指定版本
func (EventContents) TableVersion() string {
	return "0.5"
}


// EventContentsPublisher 枚举类型定义
type EventContentsPublisher string

const (
	EventContentsPublisher_NONE EventContentsPublisher = "none"
	EventContentsPublisher_NC_KOREA EventContentsPublisher = "nc-korea"
	EventContentsPublisher_TENCENT EventContentsPublisher = "tencent"
	EventContentsPublisher_NC_TAIWAN EventContentsPublisher = "nc-taiwan"
	EventContentsPublisher_NC_JAPAN EventContentsPublisher = "nc-japan"
	EventContentsPublisher_NC_WEST EventContentsPublisher = "nc-west"
	EventContentsPublisher_INNOVA EventContentsPublisher = "innova"
	EventContentsPublisher_RNCS EventContentsPublisher = "rncs"
	EventContentsPublisher_RTX EventContentsPublisher = "rtx"
	EventContentsPublisher_ZNCS EventContentsPublisher = "zncs"
	EventContentsPublisher_ZTX EventContentsPublisher = "ztx"
	EventContentsPublisher_ALL EventContentsPublisher = "all"
)

func (t *EventContentsPublisher) UnmarshalText(text []byte) error {
	*t = EventContentsPublisher(string(text))
	return nil
}

