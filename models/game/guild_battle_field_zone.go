package game

import (
	"bnszs-data/models"
)

// GuildBattleFieldZone 模型
type GuildBattleFieldZone struct {
	models.Record
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                       string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Group                      string `bns:"group;max:0" json:"group" xml:"group,attr"`
	Effect                     []string `bns:"effect;repeat:2;max:0" json:"effect" xml:"effect,attr"`
	RespawnEffect              string `bns:"respawn-effect;max:0" json:"respawn-effect" xml:"respawn-effect,attr"`
	RespawnDelay               string `bns:"respawn-delay;min:-2147483647;default:0" json:"respawn-delay" xml:"respawn-delay,attr"`
	Refiner                    []string `bns:"refiner;repeat:3;max:0" json:"refiner" xml:"refiner,attr"`
	RespawnByRefiner           []string `bns:"respawn-by-refiner;repeat:3;max:0" json:"respawn-by-refiner" xml:"respawn-by-refiner,attr"`
	Airdash1ByRefiner          []string `bns:"airdash-1-by-refiner;repeat:3;max:0" json:"airdash-1-by-refiner" xml:"airdash-1-by-refiner,attr"`
	Airdash2ByRefiner          []string `bns:"airdash-2-by-refiner;repeat:3;max:0" json:"airdash-2-by-refiner" xml:"airdash-2-by-refiner,attr"`
	GuildBattleFieldZoneName2  string `bns:"guild-battle-field-zone-name2;max:0" json:"guild-battle-field-zone-name2" xml:"guild-battle-field-zone-name2,attr"`
	GuildBattleFieldZoneDesc   string `bns:"guild-battle-field-zone-desc;max:0" json:"guild-battle-field-zone-desc" xml:"guild-battle-field-zone-desc,attr"`
	ThumbnailImage             string `bns:"thumbnail-image;max:70" json:"thumbnail-image" xml:"thumbnail-image,attr"`
	RewardSummary              string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	LastBoss                   string `bns:"last-boss;max:0" json:"last-boss" xml:"last-boss,attr"`
	PcSpawnId                  []int16 `bns:"pc-spawn-id;repeat:6;min:-32768;max:32767;default:0" json:"pc-spawn-id" xml:"pc-spawn-id,attr"`
	PcSpawnIdCount             int8 `bns:"pc-spawn-id-count;min:-128;max:127;default:0" json:"pc-spawn-id-count" xml:"pc-spawn-id-count,attr"`
	GateReplica                []string `bns:"gate-replica;repeat:6;max:0" json:"gate-replica" xml:"gate-replica,attr"`
	GateOpenReadyMinute        int8 `bns:"gate-open-ready-minute;min:-128;max:59;default:0" json:"gate-open-ready-minute" xml:"gate-open-ready-minute,attr"`
	SunGateOpenHour            []int8 `bns:"sun-gate-open-hour;repeat:12;min:-128;max:23;default:-1" json:"sun-gate-open-hour" xml:"sun-gate-open-hour,attr"`
	SunGateOpenMinute          []int8 `bns:"sun-gate-open-minute;repeat:12;min:-128;max:59;default:-1" json:"sun-gate-open-minute" xml:"sun-gate-open-minute,attr"`
	SunGateOpenDuration        []int16 `bns:"sun-gate-open-duration;repeat:12;max:32767;default:0" json:"sun-gate-open-duration" xml:"sun-gate-open-duration,attr"`
	SunZoneOpenHour            int8 `bns:"sun-zone-open-hour;min:-128;max:23;default:-1" json:"sun-zone-open-hour" xml:"sun-zone-open-hour,attr"`
	SunZoneOpenMinute          int8 `bns:"sun-zone-open-minute;min:-128;max:59;default:-1" json:"sun-zone-open-minute" xml:"sun-zone-open-minute,attr"`
	SunZoneCloseHour           int8 `bns:"sun-zone-close-hour;min:-128;max:23;default:-1" json:"sun-zone-close-hour" xml:"sun-zone-close-hour,attr"`
	SunZoneCloseMinute         int8 `bns:"sun-zone-close-minute;min:-128;max:59;default:-1" json:"sun-zone-close-minute" xml:"sun-zone-close-minute,attr"`
	MonGateOpenHour            []int8 `bns:"mon-gate-open-hour;repeat:12;min:-128;max:23;default:-1" json:"mon-gate-open-hour" xml:"mon-gate-open-hour,attr"`
	MonGateOpenMinute          []int8 `bns:"mon-gate-open-minute;repeat:12;min:-128;max:59;default:-1" json:"mon-gate-open-minute" xml:"mon-gate-open-minute,attr"`
	MonGateOpenDuration        []int16 `bns:"mon-gate-open-duration;repeat:12;max:32767;default:0" json:"mon-gate-open-duration" xml:"mon-gate-open-duration,attr"`
	MonZoneOpenHour            int8 `bns:"mon-zone-open-hour;min:-128;max:23;default:-1" json:"mon-zone-open-hour" xml:"mon-zone-open-hour,attr"`
	MonZoneOpenMinute          int8 `bns:"mon-zone-open-minute;min:-128;max:59;default:-1" json:"mon-zone-open-minute" xml:"mon-zone-open-minute,attr"`
	MonZoneCloseHour           int8 `bns:"mon-zone-close-hour;min:-128;max:23;default:-1" json:"mon-zone-close-hour" xml:"mon-zone-close-hour,attr"`
	MonZoneCloseMinute         int8 `bns:"mon-zone-close-minute;min:-128;max:59;default:-1" json:"mon-zone-close-minute" xml:"mon-zone-close-minute,attr"`
	TueGateOpenHour            []int8 `bns:"tue-gate-open-hour;repeat:12;min:-128;max:23;default:-1" json:"tue-gate-open-hour" xml:"tue-gate-open-hour,attr"`
	TueGateOpenMinute          []int8 `bns:"tue-gate-open-minute;repeat:12;min:-128;max:59;default:-1" json:"tue-gate-open-minute" xml:"tue-gate-open-minute,attr"`
	TueGateOpenDuration        []int16 `bns:"tue-gate-open-duration;repeat:12;max:32767;default:0" json:"tue-gate-open-duration" xml:"tue-gate-open-duration,attr"`
	TueZoneOpenHour            int8 `bns:"tue-zone-open-hour;min:-128;max:23;default:-1" json:"tue-zone-open-hour" xml:"tue-zone-open-hour,attr"`
	TueZoneOpenMinute          int8 `bns:"tue-zone-open-minute;min:-128;max:59;default:-1" json:"tue-zone-open-minute" xml:"tue-zone-open-minute,attr"`
	TueZoneCloseHour           int8 `bns:"tue-zone-close-hour;min:-128;max:23;default:-1" json:"tue-zone-close-hour" xml:"tue-zone-close-hour,attr"`
	TueZoneCloseMinute         int8 `bns:"tue-zone-close-minute;min:-128;max:59;default:-1" json:"tue-zone-close-minute" xml:"tue-zone-close-minute,attr"`
	WedGateOpenHour            []int8 `bns:"wed-gate-open-hour;repeat:12;min:-128;max:23;default:-1" json:"wed-gate-open-hour" xml:"wed-gate-open-hour,attr"`
	WedGateOpenMinute          []int8 `bns:"wed-gate-open-minute;repeat:12;min:-128;max:59;default:-1" json:"wed-gate-open-minute" xml:"wed-gate-open-minute,attr"`
	WedGateOpenDuration        []int16 `bns:"wed-gate-open-duration;repeat:12;max:32767;default:0" json:"wed-gate-open-duration" xml:"wed-gate-open-duration,attr"`
	WedZoneOpenHour            int8 `bns:"wed-zone-open-hour;min:-128;max:23;default:-1" json:"wed-zone-open-hour" xml:"wed-zone-open-hour,attr"`
	WedZoneOpenMinute          int8 `bns:"wed-zone-open-minute;min:-128;max:59;default:-1" json:"wed-zone-open-minute" xml:"wed-zone-open-minute,attr"`
	WedZoneCloseHour           int8 `bns:"wed-zone-close-hour;min:-128;max:23;default:-1" json:"wed-zone-close-hour" xml:"wed-zone-close-hour,attr"`
	WedZoneCloseMinute         int8 `bns:"wed-zone-close-minute;min:-128;max:59;default:-1" json:"wed-zone-close-minute" xml:"wed-zone-close-minute,attr"`
	ThuGateOpenHour            []int8 `bns:"thu-gate-open-hour;repeat:12;min:-128;max:23;default:-1" json:"thu-gate-open-hour" xml:"thu-gate-open-hour,attr"`
	ThuGateOpenMinute          []int8 `bns:"thu-gate-open-minute;repeat:12;min:-128;max:59;default:-1" json:"thu-gate-open-minute" xml:"thu-gate-open-minute,attr"`
	ThuGateOpenDuration        []int16 `bns:"thu-gate-open-duration;repeat:12;max:32767;default:0" json:"thu-gate-open-duration" xml:"thu-gate-open-duration,attr"`
	ThuZoneOpenHour            int8 `bns:"thu-zone-open-hour;min:-128;max:23;default:-1" json:"thu-zone-open-hour" xml:"thu-zone-open-hour,attr"`
	ThuZoneOpenMinute          int8 `bns:"thu-zone-open-minute;min:-128;max:59;default:-1" json:"thu-zone-open-minute" xml:"thu-zone-open-minute,attr"`
	ThuZoneCloseHour           int8 `bns:"thu-zone-close-hour;min:-128;max:23;default:-1" json:"thu-zone-close-hour" xml:"thu-zone-close-hour,attr"`
	ThuZoneCloseMinute         int8 `bns:"thu-zone-close-minute;min:-128;max:59;default:-1" json:"thu-zone-close-minute" xml:"thu-zone-close-minute,attr"`
	FriGateOpenHour            []int8 `bns:"fri-gate-open-hour;repeat:12;min:-128;max:23;default:-1" json:"fri-gate-open-hour" xml:"fri-gate-open-hour,attr"`
	FriGateOpenMinute          []int8 `bns:"fri-gate-open-minute;repeat:12;min:-128;max:59;default:-1" json:"fri-gate-open-minute" xml:"fri-gate-open-minute,attr"`
	FriGateOpenDuration        []int16 `bns:"fri-gate-open-duration;repeat:12;max:32767;default:0" json:"fri-gate-open-duration" xml:"fri-gate-open-duration,attr"`
	FriZoneOpenHour            int8 `bns:"fri-zone-open-hour;min:-128;max:23;default:-1" json:"fri-zone-open-hour" xml:"fri-zone-open-hour,attr"`
	FriZoneOpenMinute          int8 `bns:"fri-zone-open-minute;min:-128;max:59;default:-1" json:"fri-zone-open-minute" xml:"fri-zone-open-minute,attr"`
	FriZoneCloseHour           int8 `bns:"fri-zone-close-hour;min:-128;max:23;default:-1" json:"fri-zone-close-hour" xml:"fri-zone-close-hour,attr"`
	FriZoneCloseMinute         int8 `bns:"fri-zone-close-minute;min:-128;max:59;default:-1" json:"fri-zone-close-minute" xml:"fri-zone-close-minute,attr"`
	SatGateOpenHour            []int8 `bns:"sat-gate-open-hour;repeat:12;min:-128;max:23;default:-1" json:"sat-gate-open-hour" xml:"sat-gate-open-hour,attr"`
	SatGateOpenMinute          []int8 `bns:"sat-gate-open-minute;repeat:12;min:-128;max:59;default:-1" json:"sat-gate-open-minute" xml:"sat-gate-open-minute,attr"`
	SatGateOpenDuration        []int16 `bns:"sat-gate-open-duration;repeat:12;max:32767;default:0" json:"sat-gate-open-duration" xml:"sat-gate-open-duration,attr"`
	SatZoneOpenHour            int8 `bns:"sat-zone-open-hour;min:-128;max:23;default:-1" json:"sat-zone-open-hour" xml:"sat-zone-open-hour,attr"`
	SatZoneOpenMinute          int8 `bns:"sat-zone-open-minute;min:-128;max:59;default:-1" json:"sat-zone-open-minute" xml:"sat-zone-open-minute,attr"`
	SatZoneCloseHour           int8 `bns:"sat-zone-close-hour;min:-128;max:23;default:-1" json:"sat-zone-close-hour" xml:"sat-zone-close-hour,attr"`
	SatZoneCloseMinute         int8 `bns:"sat-zone-close-minute;min:-128;max:59;default:-1" json:"sat-zone-close-minute" xml:"sat-zone-close-minute,attr"`
	RequiredLevelMin           int8 `bns:"required-level-min;max:127;default:0" json:"required-level-min" xml:"required-level-min,attr"`
	RequiredLevelMax           int8 `bns:"required-level-max;max:127;default:0" json:"required-level-max" xml:"required-level-max,attr"`
	RequiredFactionScore       int16 `bns:"required-faction-score;max:32767;default:0" json:"required-faction-score" xml:"required-faction-score,attr"`
}

// 指定表名
func (GuildBattleFieldZone) TableName() string {
	return "GuildBattleFieldZoneData.xml"
}

// 指定版本
func (GuildBattleFieldZone) TableVersion() string {
	return "0.18"
}

