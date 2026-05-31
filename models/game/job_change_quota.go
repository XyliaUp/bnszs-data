package game

import (
	"bnszs-data/models"
)

// JobChangeQuota 模型
type JobChangeQuota struct {
	models.Record
	Id              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	WorldClusterId  int16 `bns:"world-cluster-id;required:true;min:-32768;max:32767" json:"world-cluster-id" xml:"world-cluster-id,attr"`
	StartTime       string `bns:"start-time;required:true;max:0" json:"start-time" xml:"start-time,attr"`
	EndTime         string `bns:"end-time;required:true;max:0" json:"end-time" xml:"end-time,attr"`
	Job             models.JobSeq `bns:"job;repeat:30;max:0;default:job-none" json:"job" xml:"job,attr"`
	QuotaMon        []int16 `bns:"quota-mon;repeat:30;min:-32768;max:32767;default:0" json:"quota-mon" xml:"quota-mon,attr"`
	QuotaTue        []int16 `bns:"quota-tue;repeat:30;min:-32768;max:32767;default:0" json:"quota-tue" xml:"quota-tue,attr"`
	QuotaWed        []int16 `bns:"quota-wed;repeat:30;min:-32768;max:32767;default:0" json:"quota-wed" xml:"quota-wed,attr"`
	QuotaThu        []int16 `bns:"quota-thu;repeat:30;min:-32768;max:32767;default:0" json:"quota-thu" xml:"quota-thu,attr"`
	QuotaFri        []int16 `bns:"quota-fri;repeat:30;min:-32768;max:32767;default:0" json:"quota-fri" xml:"quota-fri,attr"`
	QuotaSat        []int16 `bns:"quota-sat;repeat:30;min:-32768;max:32767;default:0" json:"quota-sat" xml:"quota-sat,attr"`
	QuotaSun        []int16 `bns:"quota-sun;repeat:30;min:-32768;max:32767;default:0" json:"quota-sun" xml:"quota-sun,attr"`
}

// 指定表名
func (JobChangeQuota) TableName() string {
	return "JobChangeQuotaData.xml"
}

// 指定版本
func (JobChangeQuota) TableVersion() string {
	return "1.0"
}

