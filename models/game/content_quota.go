package game

import (
	"bnszs-data/models"
)

// ContentQuota 模型
type ContentQuota struct {
	models.Record
	Id                                 int32 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias                              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                          ContentQuotaPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	MinValue                           int64 `bns:"min-value;required:true;max:9223372036854775807" json:"min-value" xml:"min-value,attr"`
	MaxValue                           int64 `bns:"max-value;required:true;max:9223372036854775807" json:"max-value" xml:"max-value,attr"`
	Version                            int16 `bns:"version;required:true;min:1;max:100" json:"version" xml:"version,attr"`
	TargetType                         ContentQuotaTargetType `bns:"target-type;max:0;default:character" json:"target-type" xml:"target-type,attr"`
	ExpirationTime                     string `bns:"expiration-time;max:0" json:"expiration-time" xml:"expiration-time,attr"`
	ChargeInterval                     ContentQuotaChargeInterval `bns:"charge-interval;required:true;max:0" json:"charge-interval" xml:"charge-interval,attr"`
	ChargeDayOfWeek                    ContentQuotaChargeDayOfWeek `bns:"charge-day-of-week;max:0;default:sun" json:"charge-day-of-week" xml:"charge-day-of-week,attr"`
	ChargeTime                         int8 `bns:"charge-time;max:23;default:0" json:"charge-time" xml:"charge-time,attr"`
	ChargeAmountPerInterval            int64 `bns:"charge-amount-per-interval;required:true;max:9223372036854775807" json:"charge-amount-per-interval" xml:"charge-amount-per-interval,attr"`
	ConsumeKeyRecord                   bool `bns:"consume-key-record;required:true;max:0" json:"consume-key-record" xml:"consume-key-record,attr"`
	ConsumeOrder                       []string `bns:"consume-order;repeat:4;max:0" json:"consume-order" xml:"consume-order,attr"`
	ContentQuotaVitality               ContentQuotaVitality `bns:"vitality" json:"vitality" xml:"vitality"`
	ContentQuotaShopSale               ContentQuotaShopSale `bns:"shop-sale" json:"shop-sale" xml:"shop-sale"`
	ContentQuotaGuildBattleField       ContentQuotaGuildBattleField `bns:"guild-battle-field" json:"guild-battle-field" xml:"guild-battle-field"`
	ContentQuotaPublicRaid             ContentQuotaPublicRaid `bns:"public-raid" json:"public-raid" xml:"public-raid"`
	ContentQuotaMentorQuest            ContentQuotaMentorQuest `bns:"mentor-quest" json:"mentor-quest" xml:"mentor-quest"`
	ContentQuotaMenteeQuest            ContentQuotaMenteeQuest `bns:"mentee-quest" json:"mentee-quest" xml:"mentee-quest"`
	ContentQuotaLifeContents           ContentQuotaLifeContents `bns:"life-contents" json:"life-contents" xml:"life-contents"`
	ContentQuotaQuestRewardHongmoon    ContentQuotaQuestRewardHongmoon `bns:"quest-reward-hongmoon" json:"quest-reward-hongmoon" xml:"quest-reward-hongmoon"`
	ContentQuotaQuestRewardMembership  ContentQuotaQuestRewardMembership `bns:"quest-reward-membership" json:"quest-reward-membership" xml:"quest-reward-membership"`
	ContentQuotaQuestRewardPccafe      ContentQuotaQuestRewardPccafe `bns:"quest-reward-pccafe" json:"quest-reward-pccafe" xml:"quest-reward-pccafe"`
	ContentQuotaItemBuy1               ContentQuotaItemBuy1 `bns:"item-buy-1" json:"item-buy-1" xml:"item-buy-1"`
	ContentQuotaItemBuy2               ContentQuotaItemBuy2 `bns:"item-buy-2" json:"item-buy-2" xml:"item-buy-2"`
	ContentQuotaItemBuy3               ContentQuotaItemBuy3 `bns:"item-buy-3" json:"item-buy-3" xml:"item-buy-3"`
	ContentQuotaItemBuy4               ContentQuotaItemBuy4 `bns:"item-buy-4" json:"item-buy-4" xml:"item-buy-4"`
	ContentQuotaItemBuy5               ContentQuotaItemBuy5 `bns:"item-buy-5" json:"item-buy-5" xml:"item-buy-5"`
	ContentQuotaItemBuy6               ContentQuotaItemBuy6 `bns:"item-buy-6" json:"item-buy-6" xml:"item-buy-6"`
	ContentQuotaItemBuy7               ContentQuotaItemBuy7 `bns:"item-buy-7" json:"item-buy-7" xml:"item-buy-7"`
	ContentQuotaItemBuy8               ContentQuotaItemBuy8 `bns:"item-buy-8" json:"item-buy-8" xml:"item-buy-8"`
	ContentQuotaItemBuy9               ContentQuotaItemBuy9 `bns:"item-buy-9" json:"item-buy-9" xml:"item-buy-9"`
	ContentQuotaItemBuy10              ContentQuotaItemBuy10 `bns:"item-buy-10" json:"item-buy-10" xml:"item-buy-10"`
	ContentQuotaItemBuy11              ContentQuotaItemBuy11 `bns:"item-buy-11" json:"item-buy-11" xml:"item-buy-11"`
	ContentQuotaItemBuy12              ContentQuotaItemBuy12 `bns:"item-buy-12" json:"item-buy-12" xml:"item-buy-12"`
	ContentQuotaItemBuy13              ContentQuotaItemBuy13 `bns:"item-buy-13" json:"item-buy-13" xml:"item-buy-13"`
	ContentQuotaItemBuy14              ContentQuotaItemBuy14 `bns:"item-buy-14" json:"item-buy-14" xml:"item-buy-14"`
	ContentQuotaItemBuy15              ContentQuotaItemBuy15 `bns:"item-buy-15" json:"item-buy-15" xml:"item-buy-15"`
	ContentQuotaItemBuy16              ContentQuotaItemBuy16 `bns:"item-buy-16" json:"item-buy-16" xml:"item-buy-16"`
	ContentQuotaItemBuy17              ContentQuotaItemBuy17 `bns:"item-buy-17" json:"item-buy-17" xml:"item-buy-17"`
	ContentQuotaItemBuy18              ContentQuotaItemBuy18 `bns:"item-buy-18" json:"item-buy-18" xml:"item-buy-18"`
	ContentQuotaItemBuy19              ContentQuotaItemBuy19 `bns:"item-buy-19" json:"item-buy-19" xml:"item-buy-19"`
	ContentQuotaItemBuy20              ContentQuotaItemBuy20 `bns:"item-buy-20" json:"item-buy-20" xml:"item-buy-20"`
	ContentQuotaItemBuy21              ContentQuotaItemBuy21 `bns:"item-buy-21" json:"item-buy-21" xml:"item-buy-21"`
	ContentQuotaItemBuy22              ContentQuotaItemBuy22 `bns:"item-buy-22" json:"item-buy-22" xml:"item-buy-22"`
	ContentQuotaItemBuy23              ContentQuotaItemBuy23 `bns:"item-buy-23" json:"item-buy-23" xml:"item-buy-23"`
	ContentQuotaItemBuy24              ContentQuotaItemBuy24 `bns:"item-buy-24" json:"item-buy-24" xml:"item-buy-24"`
	ContentQuotaItemBuy25              ContentQuotaItemBuy25 `bns:"item-buy-25" json:"item-buy-25" xml:"item-buy-25"`
	ContentQuotaItemBuy26              ContentQuotaItemBuy26 `bns:"item-buy-26" json:"item-buy-26" xml:"item-buy-26"`
	ContentQuotaItemBuy27              ContentQuotaItemBuy27 `bns:"item-buy-27" json:"item-buy-27" xml:"item-buy-27"`
	ContentQuotaItemBuy28              ContentQuotaItemBuy28 `bns:"item-buy-28" json:"item-buy-28" xml:"item-buy-28"`
	ContentQuotaItemBuy29              ContentQuotaItemBuy29 `bns:"item-buy-29" json:"item-buy-29" xml:"item-buy-29"`
	ContentQuotaItemBuy30              ContentQuotaItemBuy30 `bns:"item-buy-30" json:"item-buy-30" xml:"item-buy-30"`
	ContentQuotaItemBuy31              ContentQuotaItemBuy31 `bns:"item-buy-31" json:"item-buy-31" xml:"item-buy-31"`
	ContentQuotaItemBuy32              ContentQuotaItemBuy32 `bns:"item-buy-32" json:"item-buy-32" xml:"item-buy-32"`
	ContentQuotaItemBuy33              ContentQuotaItemBuy33 `bns:"item-buy-33" json:"item-buy-33" xml:"item-buy-33"`
	ContentQuotaItemBuy34              ContentQuotaItemBuy34 `bns:"item-buy-34" json:"item-buy-34" xml:"item-buy-34"`
	ContentQuotaItemBuy35              ContentQuotaItemBuy35 `bns:"item-buy-35" json:"item-buy-35" xml:"item-buy-35"`
	ContentQuotaItemBuy36              ContentQuotaItemBuy36 `bns:"item-buy-36" json:"item-buy-36" xml:"item-buy-36"`
	ContentQuotaItemBuy37              ContentQuotaItemBuy37 `bns:"item-buy-37" json:"item-buy-37" xml:"item-buy-37"`
	ContentQuotaItemBuy38              ContentQuotaItemBuy38 `bns:"item-buy-38" json:"item-buy-38" xml:"item-buy-38"`
	ContentQuotaItemBuy39              ContentQuotaItemBuy39 `bns:"item-buy-39" json:"item-buy-39" xml:"item-buy-39"`
	ContentQuotaItemBuy40              ContentQuotaItemBuy40 `bns:"item-buy-40" json:"item-buy-40" xml:"item-buy-40"`
	ContentQuotaItemBuy41              ContentQuotaItemBuy41 `bns:"item-buy-41" json:"item-buy-41" xml:"item-buy-41"`
	ContentQuotaItemBuy42              ContentQuotaItemBuy42 `bns:"item-buy-42" json:"item-buy-42" xml:"item-buy-42"`
	ContentQuotaItemBuy43              ContentQuotaItemBuy43 `bns:"item-buy-43" json:"item-buy-43" xml:"item-buy-43"`
	ContentQuotaItemBuy44              ContentQuotaItemBuy44 `bns:"item-buy-44" json:"item-buy-44" xml:"item-buy-44"`
	ContentQuotaItemBuy45              ContentQuotaItemBuy45 `bns:"item-buy-45" json:"item-buy-45" xml:"item-buy-45"`
	ContentQuotaItemBuy46              ContentQuotaItemBuy46 `bns:"item-buy-46" json:"item-buy-46" xml:"item-buy-46"`
	ContentQuotaItemBuy47              ContentQuotaItemBuy47 `bns:"item-buy-47" json:"item-buy-47" xml:"item-buy-47"`
	ContentQuotaItemBuy48              ContentQuotaItemBuy48 `bns:"item-buy-48" json:"item-buy-48" xml:"item-buy-48"`
	ContentQuotaItemBuy49              ContentQuotaItemBuy49 `bns:"item-buy-49" json:"item-buy-49" xml:"item-buy-49"`
	ContentQuotaItemBuy50              ContentQuotaItemBuy50 `bns:"item-buy-50" json:"item-buy-50" xml:"item-buy-50"`
	ContentQuotaItemBuy51              ContentQuotaItemBuy51 `bns:"item-buy-51" json:"item-buy-51" xml:"item-buy-51"`
	ContentQuotaItemBuy52              ContentQuotaItemBuy52 `bns:"item-buy-52" json:"item-buy-52" xml:"item-buy-52"`
	ContentQuotaItemBuy53              ContentQuotaItemBuy53 `bns:"item-buy-53" json:"item-buy-53" xml:"item-buy-53"`
	ContentQuotaItemBuy54              ContentQuotaItemBuy54 `bns:"item-buy-54" json:"item-buy-54" xml:"item-buy-54"`
	ContentQuotaItemBuy55              ContentQuotaItemBuy55 `bns:"item-buy-55" json:"item-buy-55" xml:"item-buy-55"`
	ContentQuotaItemBuy56              ContentQuotaItemBuy56 `bns:"item-buy-56" json:"item-buy-56" xml:"item-buy-56"`
	ContentQuotaItemBuy57              ContentQuotaItemBuy57 `bns:"item-buy-57" json:"item-buy-57" xml:"item-buy-57"`
	ContentQuotaItemBuy58              ContentQuotaItemBuy58 `bns:"item-buy-58" json:"item-buy-58" xml:"item-buy-58"`
	ContentQuotaItemBuy59              ContentQuotaItemBuy59 `bns:"item-buy-59" json:"item-buy-59" xml:"item-buy-59"`
	ContentQuotaItemBuy60              ContentQuotaItemBuy60 `bns:"item-buy-60" json:"item-buy-60" xml:"item-buy-60"`
	ContentQuotaItemBuy61              ContentQuotaItemBuy61 `bns:"item-buy-61" json:"item-buy-61" xml:"item-buy-61"`
	ContentQuotaItemBuy62              ContentQuotaItemBuy62 `bns:"item-buy-62" json:"item-buy-62" xml:"item-buy-62"`
	ContentQuotaItemBuy63              ContentQuotaItemBuy63 `bns:"item-buy-63" json:"item-buy-63" xml:"item-buy-63"`
	ContentQuotaItemBuy64              ContentQuotaItemBuy64 `bns:"item-buy-64" json:"item-buy-64" xml:"item-buy-64"`
	ContentQuotaItemBuy65              ContentQuotaItemBuy65 `bns:"item-buy-65" json:"item-buy-65" xml:"item-buy-65"`
	ContentQuotaItemBuy66              ContentQuotaItemBuy66 `bns:"item-buy-66" json:"item-buy-66" xml:"item-buy-66"`
	ContentQuotaItemBuy67              ContentQuotaItemBuy67 `bns:"item-buy-67" json:"item-buy-67" xml:"item-buy-67"`
	ContentQuotaItemBuy68              ContentQuotaItemBuy68 `bns:"item-buy-68" json:"item-buy-68" xml:"item-buy-68"`
	ContentQuotaItemBuy69              ContentQuotaItemBuy69 `bns:"item-buy-69" json:"item-buy-69" xml:"item-buy-69"`
	ContentQuotaItemBuy70              ContentQuotaItemBuy70 `bns:"item-buy-70" json:"item-buy-70" xml:"item-buy-70"`
	ContentQuotaItemBuy71              ContentQuotaItemBuy71 `bns:"item-buy-71" json:"item-buy-71" xml:"item-buy-71"`
	ContentQuotaItemBuy72              ContentQuotaItemBuy72 `bns:"item-buy-72" json:"item-buy-72" xml:"item-buy-72"`
	ContentQuotaItemBuy73              ContentQuotaItemBuy73 `bns:"item-buy-73" json:"item-buy-73" xml:"item-buy-73"`
	ContentQuotaItemBuy74              ContentQuotaItemBuy74 `bns:"item-buy-74" json:"item-buy-74" xml:"item-buy-74"`
	ContentQuotaItemBuy75              ContentQuotaItemBuy75 `bns:"item-buy-75" json:"item-buy-75" xml:"item-buy-75"`
	ContentQuotaItemBuy76              ContentQuotaItemBuy76 `bns:"item-buy-76" json:"item-buy-76" xml:"item-buy-76"`
	ContentQuotaItemBuy77              ContentQuotaItemBuy77 `bns:"item-buy-77" json:"item-buy-77" xml:"item-buy-77"`
	ContentQuotaItemBuy78              ContentQuotaItemBuy78 `bns:"item-buy-78" json:"item-buy-78" xml:"item-buy-78"`
	ContentQuotaItemBuy79              ContentQuotaItemBuy79 `bns:"item-buy-79" json:"item-buy-79" xml:"item-buy-79"`
	ContentQuotaItemBuy80              ContentQuotaItemBuy80 `bns:"item-buy-80" json:"item-buy-80" xml:"item-buy-80"`
	ContentQuotaItemBuy81              ContentQuotaItemBuy81 `bns:"item-buy-81" json:"item-buy-81" xml:"item-buy-81"`
	ContentQuotaItemBuy82              ContentQuotaItemBuy82 `bns:"item-buy-82" json:"item-buy-82" xml:"item-buy-82"`
	ContentQuotaItemBuy83              ContentQuotaItemBuy83 `bns:"item-buy-83" json:"item-buy-83" xml:"item-buy-83"`
	ContentQuotaItemBuy84              ContentQuotaItemBuy84 `bns:"item-buy-84" json:"item-buy-84" xml:"item-buy-84"`
	ContentQuotaItemBuy85              ContentQuotaItemBuy85 `bns:"item-buy-85" json:"item-buy-85" xml:"item-buy-85"`
	ContentQuotaItemBuy86              ContentQuotaItemBuy86 `bns:"item-buy-86" json:"item-buy-86" xml:"item-buy-86"`
	ContentQuotaItemBuy87              ContentQuotaItemBuy87 `bns:"item-buy-87" json:"item-buy-87" xml:"item-buy-87"`
	ContentQuotaItemBuy88              ContentQuotaItemBuy88 `bns:"item-buy-88" json:"item-buy-88" xml:"item-buy-88"`
	ContentQuotaItemBuy89              ContentQuotaItemBuy89 `bns:"item-buy-89" json:"item-buy-89" xml:"item-buy-89"`
	ContentQuotaItemBuy90              ContentQuotaItemBuy90 `bns:"item-buy-90" json:"item-buy-90" xml:"item-buy-90"`
	ContentQuotaItemBuy91              ContentQuotaItemBuy91 `bns:"item-buy-91" json:"item-buy-91" xml:"item-buy-91"`
	ContentQuotaItemBuy92              ContentQuotaItemBuy92 `bns:"item-buy-92" json:"item-buy-92" xml:"item-buy-92"`
	ContentQuotaItemBuy93              ContentQuotaItemBuy93 `bns:"item-buy-93" json:"item-buy-93" xml:"item-buy-93"`
	ContentQuotaItemBuy94              ContentQuotaItemBuy94 `bns:"item-buy-94" json:"item-buy-94" xml:"item-buy-94"`
	ContentQuotaItemBuy95              ContentQuotaItemBuy95 `bns:"item-buy-95" json:"item-buy-95" xml:"item-buy-95"`
	ContentQuotaItemBuy96              ContentQuotaItemBuy96 `bns:"item-buy-96" json:"item-buy-96" xml:"item-buy-96"`
	ContentQuotaItemBuy97              ContentQuotaItemBuy97 `bns:"item-buy-97" json:"item-buy-97" xml:"item-buy-97"`
	ContentQuotaItemBuy98              ContentQuotaItemBuy98 `bns:"item-buy-98" json:"item-buy-98" xml:"item-buy-98"`
	ContentQuotaItemBuy99              ContentQuotaItemBuy99 `bns:"item-buy-99" json:"item-buy-99" xml:"item-buy-99"`
	ContentQuotaItemBuy100             ContentQuotaItemBuy100 `bns:"item-buy-100" json:"item-buy-100" xml:"item-buy-100"`
	ContentQuotaItemBuy101             ContentQuotaItemBuy101 `bns:"item-buy-101" json:"item-buy-101" xml:"item-buy-101"`
	ContentQuotaItemBuy102             ContentQuotaItemBuy102 `bns:"item-buy-102" json:"item-buy-102" xml:"item-buy-102"`
	ContentQuotaItemBuy103             ContentQuotaItemBuy103 `bns:"item-buy-103" json:"item-buy-103" xml:"item-buy-103"`
	ContentQuotaItemBuy104             ContentQuotaItemBuy104 `bns:"item-buy-104" json:"item-buy-104" xml:"item-buy-104"`
	ContentQuotaItemBuy105             ContentQuotaItemBuy105 `bns:"item-buy-105" json:"item-buy-105" xml:"item-buy-105"`
	ContentQuotaItemBuy106             ContentQuotaItemBuy106 `bns:"item-buy-106" json:"item-buy-106" xml:"item-buy-106"`
	ContentQuotaItemBuy107             ContentQuotaItemBuy107 `bns:"item-buy-107" json:"item-buy-107" xml:"item-buy-107"`
	ContentQuotaItemBuy108             ContentQuotaItemBuy108 `bns:"item-buy-108" json:"item-buy-108" xml:"item-buy-108"`
	ContentQuotaItemBuy109             ContentQuotaItemBuy109 `bns:"item-buy-109" json:"item-buy-109" xml:"item-buy-109"`
	ContentQuotaItemBuy110             ContentQuotaItemBuy110 `bns:"item-buy-110" json:"item-buy-110" xml:"item-buy-110"`
	ContentQuotaItemBuy111             ContentQuotaItemBuy111 `bns:"item-buy-111" json:"item-buy-111" xml:"item-buy-111"`
	ContentQuotaItemBuy112             ContentQuotaItemBuy112 `bns:"item-buy-112" json:"item-buy-112" xml:"item-buy-112"`
	ContentQuotaItemBuy113             ContentQuotaItemBuy113 `bns:"item-buy-113" json:"item-buy-113" xml:"item-buy-113"`
	ContentQuotaItemBuy114             ContentQuotaItemBuy114 `bns:"item-buy-114" json:"item-buy-114" xml:"item-buy-114"`
	ContentQuotaItemBuy115             ContentQuotaItemBuy115 `bns:"item-buy-115" json:"item-buy-115" xml:"item-buy-115"`
	ContentQuotaItemBuy116             ContentQuotaItemBuy116 `bns:"item-buy-116" json:"item-buy-116" xml:"item-buy-116"`
	ContentQuotaItemBuy117             ContentQuotaItemBuy117 `bns:"item-buy-117" json:"item-buy-117" xml:"item-buy-117"`
	ContentQuotaItemBuy118             ContentQuotaItemBuy118 `bns:"item-buy-118" json:"item-buy-118" xml:"item-buy-118"`
	ContentQuotaItemBuy119             ContentQuotaItemBuy119 `bns:"item-buy-119" json:"item-buy-119" xml:"item-buy-119"`
	ContentQuotaItemBuy120             ContentQuotaItemBuy120 `bns:"item-buy-120" json:"item-buy-120" xml:"item-buy-120"`
	ContentQuotaItemBuy121             ContentQuotaItemBuy121 `bns:"item-buy-121" json:"item-buy-121" xml:"item-buy-121"`
	ContentQuotaItemBuy122             ContentQuotaItemBuy122 `bns:"item-buy-122" json:"item-buy-122" xml:"item-buy-122"`
	ContentQuotaItemBuy123             ContentQuotaItemBuy123 `bns:"item-buy-123" json:"item-buy-123" xml:"item-buy-123"`
	ContentQuotaItemBuy124             ContentQuotaItemBuy124 `bns:"item-buy-124" json:"item-buy-124" xml:"item-buy-124"`
	ContentQuotaItemBuy125             ContentQuotaItemBuy125 `bns:"item-buy-125" json:"item-buy-125" xml:"item-buy-125"`
	ContentQuotaItemBuy126             ContentQuotaItemBuy126 `bns:"item-buy-126" json:"item-buy-126" xml:"item-buy-126"`
	ContentQuotaItemBuy127             ContentQuotaItemBuy127 `bns:"item-buy-127" json:"item-buy-127" xml:"item-buy-127"`
	ContentQuotaItemBuy128             ContentQuotaItemBuy128 `bns:"item-buy-128" json:"item-buy-128" xml:"item-buy-128"`
	ContentQuotaItemBuy129             ContentQuotaItemBuy129 `bns:"item-buy-129" json:"item-buy-129" xml:"item-buy-129"`
	ContentQuotaItemBuy130             ContentQuotaItemBuy130 `bns:"item-buy-130" json:"item-buy-130" xml:"item-buy-130"`
	ContentQuotaItemBuy131             ContentQuotaItemBuy131 `bns:"item-buy-131" json:"item-buy-131" xml:"item-buy-131"`
	ContentQuotaItemBuy132             ContentQuotaItemBuy132 `bns:"item-buy-132" json:"item-buy-132" xml:"item-buy-132"`
	ContentQuotaItemBuy133             ContentQuotaItemBuy133 `bns:"item-buy-133" json:"item-buy-133" xml:"item-buy-133"`
	ContentQuotaItemBuy134             ContentQuotaItemBuy134 `bns:"item-buy-134" json:"item-buy-134" xml:"item-buy-134"`
	ContentQuotaItemBuy135             ContentQuotaItemBuy135 `bns:"item-buy-135" json:"item-buy-135" xml:"item-buy-135"`
	ContentQuotaItemBuy136             ContentQuotaItemBuy136 `bns:"item-buy-136" json:"item-buy-136" xml:"item-buy-136"`
	ContentQuotaItemBuy137             ContentQuotaItemBuy137 `bns:"item-buy-137" json:"item-buy-137" xml:"item-buy-137"`
	ContentQuotaItemBuy138             ContentQuotaItemBuy138 `bns:"item-buy-138" json:"item-buy-138" xml:"item-buy-138"`
	ContentQuotaItemBuy139             ContentQuotaItemBuy139 `bns:"item-buy-139" json:"item-buy-139" xml:"item-buy-139"`
	ContentQuotaItemBuy140             ContentQuotaItemBuy140 `bns:"item-buy-140" json:"item-buy-140" xml:"item-buy-140"`
	ContentQuotaItemBuy141             ContentQuotaItemBuy141 `bns:"item-buy-141" json:"item-buy-141" xml:"item-buy-141"`
	ContentQuotaItemBuy142             ContentQuotaItemBuy142 `bns:"item-buy-142" json:"item-buy-142" xml:"item-buy-142"`
	ContentQuotaItemBuy143             ContentQuotaItemBuy143 `bns:"item-buy-143" json:"item-buy-143" xml:"item-buy-143"`
	ContentQuotaItemBuy144             ContentQuotaItemBuy144 `bns:"item-buy-144" json:"item-buy-144" xml:"item-buy-144"`
	ContentQuotaItemBuy145             ContentQuotaItemBuy145 `bns:"item-buy-145" json:"item-buy-145" xml:"item-buy-145"`
	ContentQuotaItemBuy146             ContentQuotaItemBuy146 `bns:"item-buy-146" json:"item-buy-146" xml:"item-buy-146"`
	ContentQuotaItemBuy147             ContentQuotaItemBuy147 `bns:"item-buy-147" json:"item-buy-147" xml:"item-buy-147"`
	ContentQuotaItemBuy148             ContentQuotaItemBuy148 `bns:"item-buy-148" json:"item-buy-148" xml:"item-buy-148"`
	ContentQuotaItemBuy149             ContentQuotaItemBuy149 `bns:"item-buy-149" json:"item-buy-149" xml:"item-buy-149"`
	ContentQuotaItemBuy150             ContentQuotaItemBuy150 `bns:"item-buy-150" json:"item-buy-150" xml:"item-buy-150"`
	ContentQuotaItemBuy151             ContentQuotaItemBuy151 `bns:"item-buy-151" json:"item-buy-151" xml:"item-buy-151"`
	ContentQuotaItemBuy152             ContentQuotaItemBuy152 `bns:"item-buy-152" json:"item-buy-152" xml:"item-buy-152"`
	ContentQuotaItemBuy153             ContentQuotaItemBuy153 `bns:"item-buy-153" json:"item-buy-153" xml:"item-buy-153"`
	ContentQuotaItemBuy154             ContentQuotaItemBuy154 `bns:"item-buy-154" json:"item-buy-154" xml:"item-buy-154"`
	ContentQuotaItemBuy155             ContentQuotaItemBuy155 `bns:"item-buy-155" json:"item-buy-155" xml:"item-buy-155"`
	ContentQuotaItemBuy156             ContentQuotaItemBuy156 `bns:"item-buy-156" json:"item-buy-156" xml:"item-buy-156"`
	ContentQuotaItemBuy157             ContentQuotaItemBuy157 `bns:"item-buy-157" json:"item-buy-157" xml:"item-buy-157"`
	ContentQuotaItemBuy158             ContentQuotaItemBuy158 `bns:"item-buy-158" json:"item-buy-158" xml:"item-buy-158"`
	ContentQuotaItemBuy159             ContentQuotaItemBuy159 `bns:"item-buy-159" json:"item-buy-159" xml:"item-buy-159"`
	ContentQuotaItemBuy160             ContentQuotaItemBuy160 `bns:"item-buy-160" json:"item-buy-160" xml:"item-buy-160"`
	ContentQuotaItemBuy161             ContentQuotaItemBuy161 `bns:"item-buy-161" json:"item-buy-161" xml:"item-buy-161"`
	ContentQuotaItemBuy162             ContentQuotaItemBuy162 `bns:"item-buy-162" json:"item-buy-162" xml:"item-buy-162"`
	ContentQuotaItemBuy163             ContentQuotaItemBuy163 `bns:"item-buy-163" json:"item-buy-163" xml:"item-buy-163"`
	ContentQuotaItemBuy164             ContentQuotaItemBuy164 `bns:"item-buy-164" json:"item-buy-164" xml:"item-buy-164"`
	ContentQuotaItemBuy165             ContentQuotaItemBuy165 `bns:"item-buy-165" json:"item-buy-165" xml:"item-buy-165"`
	ContentQuotaItemBuy166             ContentQuotaItemBuy166 `bns:"item-buy-166" json:"item-buy-166" xml:"item-buy-166"`
	ContentQuotaItemBuy167             ContentQuotaItemBuy167 `bns:"item-buy-167" json:"item-buy-167" xml:"item-buy-167"`
	ContentQuotaItemBuy168             ContentQuotaItemBuy168 `bns:"item-buy-168" json:"item-buy-168" xml:"item-buy-168"`
	ContentQuotaItemBuy169             ContentQuotaItemBuy169 `bns:"item-buy-169" json:"item-buy-169" xml:"item-buy-169"`
	ContentQuotaItemBuy170             ContentQuotaItemBuy170 `bns:"item-buy-170" json:"item-buy-170" xml:"item-buy-170"`
	ContentQuotaItemBuy171             ContentQuotaItemBuy171 `bns:"item-buy-171" json:"item-buy-171" xml:"item-buy-171"`
	ContentQuotaItemBuy172             ContentQuotaItemBuy172 `bns:"item-buy-172" json:"item-buy-172" xml:"item-buy-172"`
	ContentQuotaItemBuy173             ContentQuotaItemBuy173 `bns:"item-buy-173" json:"item-buy-173" xml:"item-buy-173"`
	ContentQuotaItemBuy174             ContentQuotaItemBuy174 `bns:"item-buy-174" json:"item-buy-174" xml:"item-buy-174"`
	ContentQuotaItemBuy175             ContentQuotaItemBuy175 `bns:"item-buy-175" json:"item-buy-175" xml:"item-buy-175"`
	ContentQuotaItemBuy176             ContentQuotaItemBuy176 `bns:"item-buy-176" json:"item-buy-176" xml:"item-buy-176"`
	ContentQuotaItemBuy177             ContentQuotaItemBuy177 `bns:"item-buy-177" json:"item-buy-177" xml:"item-buy-177"`
	ContentQuotaItemBuy178             ContentQuotaItemBuy178 `bns:"item-buy-178" json:"item-buy-178" xml:"item-buy-178"`
	ContentQuotaItemBuy179             ContentQuotaItemBuy179 `bns:"item-buy-179" json:"item-buy-179" xml:"item-buy-179"`
	ContentQuotaItemBuy180             ContentQuotaItemBuy180 `bns:"item-buy-180" json:"item-buy-180" xml:"item-buy-180"`
	ContentQuotaItemBuy181             ContentQuotaItemBuy181 `bns:"item-buy-181" json:"item-buy-181" xml:"item-buy-181"`
	ContentQuotaItemBuy182             ContentQuotaItemBuy182 `bns:"item-buy-182" json:"item-buy-182" xml:"item-buy-182"`
	ContentQuotaItemBuy183             ContentQuotaItemBuy183 `bns:"item-buy-183" json:"item-buy-183" xml:"item-buy-183"`
	ContentQuotaItemBuy184             ContentQuotaItemBuy184 `bns:"item-buy-184" json:"item-buy-184" xml:"item-buy-184"`
	ContentQuotaItemBuy185             ContentQuotaItemBuy185 `bns:"item-buy-185" json:"item-buy-185" xml:"item-buy-185"`
	ContentQuotaItemBuy186             ContentQuotaItemBuy186 `bns:"item-buy-186" json:"item-buy-186" xml:"item-buy-186"`
	ContentQuotaItemBuy187             ContentQuotaItemBuy187 `bns:"item-buy-187" json:"item-buy-187" xml:"item-buy-187"`
	ContentQuotaItemBuy188             ContentQuotaItemBuy188 `bns:"item-buy-188" json:"item-buy-188" xml:"item-buy-188"`
	ContentQuotaItemBuy189             ContentQuotaItemBuy189 `bns:"item-buy-189" json:"item-buy-189" xml:"item-buy-189"`
	ContentQuotaItemBuy190             ContentQuotaItemBuy190 `bns:"item-buy-190" json:"item-buy-190" xml:"item-buy-190"`
	ContentQuotaItemBuy191             ContentQuotaItemBuy191 `bns:"item-buy-191" json:"item-buy-191" xml:"item-buy-191"`
	ContentQuotaItemBuy192             ContentQuotaItemBuy192 `bns:"item-buy-192" json:"item-buy-192" xml:"item-buy-192"`
	ContentQuotaItemBuy193             ContentQuotaItemBuy193 `bns:"item-buy-193" json:"item-buy-193" xml:"item-buy-193"`
	ContentQuotaItemBuy194             ContentQuotaItemBuy194 `bns:"item-buy-194" json:"item-buy-194" xml:"item-buy-194"`
	ContentQuotaItemBuy195             ContentQuotaItemBuy195 `bns:"item-buy-195" json:"item-buy-195" xml:"item-buy-195"`
	ContentQuotaItemBuy196             ContentQuotaItemBuy196 `bns:"item-buy-196" json:"item-buy-196" xml:"item-buy-196"`
	ContentQuotaItemBuy197             ContentQuotaItemBuy197 `bns:"item-buy-197" json:"item-buy-197" xml:"item-buy-197"`
	ContentQuotaItemBuy198             ContentQuotaItemBuy198 `bns:"item-buy-198" json:"item-buy-198" xml:"item-buy-198"`
	ContentQuotaItemBuy199             ContentQuotaItemBuy199 `bns:"item-buy-199" json:"item-buy-199" xml:"item-buy-199"`
	ContentQuotaItemBuy200             ContentQuotaItemBuy200 `bns:"item-buy-200" json:"item-buy-200" xml:"item-buy-200"`
	ContentQuotaItemBuy201             ContentQuotaItemBuy201 `bns:"item-buy-201" json:"item-buy-201" xml:"item-buy-201"`
	ContentQuotaItemBuy202             ContentQuotaItemBuy202 `bns:"item-buy-202" json:"item-buy-202" xml:"item-buy-202"`
	ContentQuotaItemBuy203             ContentQuotaItemBuy203 `bns:"item-buy-203" json:"item-buy-203" xml:"item-buy-203"`
	ContentQuotaItemBuy204             ContentQuotaItemBuy204 `bns:"item-buy-204" json:"item-buy-204" xml:"item-buy-204"`
	ContentQuotaItemBuy205             ContentQuotaItemBuy205 `bns:"item-buy-205" json:"item-buy-205" xml:"item-buy-205"`
	ContentQuotaItemBuy206             ContentQuotaItemBuy206 `bns:"item-buy-206" json:"item-buy-206" xml:"item-buy-206"`
	ContentQuotaItemBuy207             ContentQuotaItemBuy207 `bns:"item-buy-207" json:"item-buy-207" xml:"item-buy-207"`
	ContentQuotaItemBuy208             ContentQuotaItemBuy208 `bns:"item-buy-208" json:"item-buy-208" xml:"item-buy-208"`
	ContentQuotaItemBuy209             ContentQuotaItemBuy209 `bns:"item-buy-209" json:"item-buy-209" xml:"item-buy-209"`
	ContentQuotaItemBuy210             ContentQuotaItemBuy210 `bns:"item-buy-210" json:"item-buy-210" xml:"item-buy-210"`
	ContentQuotaItemBuy211             ContentQuotaItemBuy211 `bns:"item-buy-211" json:"item-buy-211" xml:"item-buy-211"`
	ContentQuotaItemBuy212             ContentQuotaItemBuy212 `bns:"item-buy-212" json:"item-buy-212" xml:"item-buy-212"`
	ContentQuotaItemBuy213             ContentQuotaItemBuy213 `bns:"item-buy-213" json:"item-buy-213" xml:"item-buy-213"`
	ContentQuotaItemBuy214             ContentQuotaItemBuy214 `bns:"item-buy-214" json:"item-buy-214" xml:"item-buy-214"`
	ContentQuotaItemBuy215             ContentQuotaItemBuy215 `bns:"item-buy-215" json:"item-buy-215" xml:"item-buy-215"`
	ContentQuotaItemBuy216             ContentQuotaItemBuy216 `bns:"item-buy-216" json:"item-buy-216" xml:"item-buy-216"`
	ContentQuotaItemBuy217             ContentQuotaItemBuy217 `bns:"item-buy-217" json:"item-buy-217" xml:"item-buy-217"`
	ContentQuotaItemBuy218             ContentQuotaItemBuy218 `bns:"item-buy-218" json:"item-buy-218" xml:"item-buy-218"`
	ContentQuotaItemBuy219             ContentQuotaItemBuy219 `bns:"item-buy-219" json:"item-buy-219" xml:"item-buy-219"`
	ContentQuotaItemBuy220             ContentQuotaItemBuy220 `bns:"item-buy-220" json:"item-buy-220" xml:"item-buy-220"`
	ContentQuotaItemBuy221             ContentQuotaItemBuy221 `bns:"item-buy-221" json:"item-buy-221" xml:"item-buy-221"`
	ContentQuotaItemBuy222             ContentQuotaItemBuy222 `bns:"item-buy-222" json:"item-buy-222" xml:"item-buy-222"`
	ContentQuotaItemBuy223             ContentQuotaItemBuy223 `bns:"item-buy-223" json:"item-buy-223" xml:"item-buy-223"`
	ContentQuotaItemBuy224             ContentQuotaItemBuy224 `bns:"item-buy-224" json:"item-buy-224" xml:"item-buy-224"`
	ContentQuotaItemBuy225             ContentQuotaItemBuy225 `bns:"item-buy-225" json:"item-buy-225" xml:"item-buy-225"`
	ContentQuotaItemBuy226             ContentQuotaItemBuy226 `bns:"item-buy-226" json:"item-buy-226" xml:"item-buy-226"`
	ContentQuotaItemBuy227             ContentQuotaItemBuy227 `bns:"item-buy-227" json:"item-buy-227" xml:"item-buy-227"`
	ContentQuotaItemBuy228             ContentQuotaItemBuy228 `bns:"item-buy-228" json:"item-buy-228" xml:"item-buy-228"`
	ContentQuotaItemBuy229             ContentQuotaItemBuy229 `bns:"item-buy-229" json:"item-buy-229" xml:"item-buy-229"`
	ContentQuotaItemBuy230             ContentQuotaItemBuy230 `bns:"item-buy-230" json:"item-buy-230" xml:"item-buy-230"`
	ContentQuotaItemBuy231             ContentQuotaItemBuy231 `bns:"item-buy-231" json:"item-buy-231" xml:"item-buy-231"`
	ContentQuotaItemBuy232             ContentQuotaItemBuy232 `bns:"item-buy-232" json:"item-buy-232" xml:"item-buy-232"`
	ContentQuotaItemBuy233             ContentQuotaItemBuy233 `bns:"item-buy-233" json:"item-buy-233" xml:"item-buy-233"`
	ContentQuotaItemBuy234             ContentQuotaItemBuy234 `bns:"item-buy-234" json:"item-buy-234" xml:"item-buy-234"`
	ContentQuotaItemBuy235             ContentQuotaItemBuy235 `bns:"item-buy-235" json:"item-buy-235" xml:"item-buy-235"`
	ContentQuotaItemBuy236             ContentQuotaItemBuy236 `bns:"item-buy-236" json:"item-buy-236" xml:"item-buy-236"`
	ContentQuotaItemBuy237             ContentQuotaItemBuy237 `bns:"item-buy-237" json:"item-buy-237" xml:"item-buy-237"`
	ContentQuotaItemBuy238             ContentQuotaItemBuy238 `bns:"item-buy-238" json:"item-buy-238" xml:"item-buy-238"`
	ContentQuotaItemBuy239             ContentQuotaItemBuy239 `bns:"item-buy-239" json:"item-buy-239" xml:"item-buy-239"`
	ContentQuotaItemBuy240             ContentQuotaItemBuy240 `bns:"item-buy-240" json:"item-buy-240" xml:"item-buy-240"`
	ContentQuotaItemBuy241             ContentQuotaItemBuy241 `bns:"item-buy-241" json:"item-buy-241" xml:"item-buy-241"`
	ContentQuotaItemBuy242             ContentQuotaItemBuy242 `bns:"item-buy-242" json:"item-buy-242" xml:"item-buy-242"`
	ContentQuotaItemBuy243             ContentQuotaItemBuy243 `bns:"item-buy-243" json:"item-buy-243" xml:"item-buy-243"`
	ContentQuotaItemBuy244             ContentQuotaItemBuy244 `bns:"item-buy-244" json:"item-buy-244" xml:"item-buy-244"`
	ContentQuotaItemBuy245             ContentQuotaItemBuy245 `bns:"item-buy-245" json:"item-buy-245" xml:"item-buy-245"`
	ContentQuotaItemBuy246             ContentQuotaItemBuy246 `bns:"item-buy-246" json:"item-buy-246" xml:"item-buy-246"`
	ContentQuotaItemBuy247             ContentQuotaItemBuy247 `bns:"item-buy-247" json:"item-buy-247" xml:"item-buy-247"`
	ContentQuotaItemBuy248             ContentQuotaItemBuy248 `bns:"item-buy-248" json:"item-buy-248" xml:"item-buy-248"`
	ContentQuotaItemBuy249             ContentQuotaItemBuy249 `bns:"item-buy-249" json:"item-buy-249" xml:"item-buy-249"`
	ContentQuotaItemBuy250             ContentQuotaItemBuy250 `bns:"item-buy-250" json:"item-buy-250" xml:"item-buy-250"`
	ContentQuotaItemBuy251             ContentQuotaItemBuy251 `bns:"item-buy-251" json:"item-buy-251" xml:"item-buy-251"`
	ContentQuotaItemBuy252             ContentQuotaItemBuy252 `bns:"item-buy-252" json:"item-buy-252" xml:"item-buy-252"`
	ContentQuotaItemBuy253             ContentQuotaItemBuy253 `bns:"item-buy-253" json:"item-buy-253" xml:"item-buy-253"`
	ContentQuotaItemBuy254             ContentQuotaItemBuy254 `bns:"item-buy-254" json:"item-buy-254" xml:"item-buy-254"`
	ContentQuotaItemBuy255             ContentQuotaItemBuy255 `bns:"item-buy-255" json:"item-buy-255" xml:"item-buy-255"`
	ContentQuotaItemBuy256             ContentQuotaItemBuy256 `bns:"item-buy-256" json:"item-buy-256" xml:"item-buy-256"`
	ContentQuotaItemBuy257             ContentQuotaItemBuy257 `bns:"item-buy-257" json:"item-buy-257" xml:"item-buy-257"`
	ContentQuotaItemBuy258             ContentQuotaItemBuy258 `bns:"item-buy-258" json:"item-buy-258" xml:"item-buy-258"`
	ContentQuotaItemBuy259             ContentQuotaItemBuy259 `bns:"item-buy-259" json:"item-buy-259" xml:"item-buy-259"`
	ContentQuotaItemBuy260             ContentQuotaItemBuy260 `bns:"item-buy-260" json:"item-buy-260" xml:"item-buy-260"`
	ContentQuotaItemBuy261             ContentQuotaItemBuy261 `bns:"item-buy-261" json:"item-buy-261" xml:"item-buy-261"`
	ContentQuotaItemBuy262             ContentQuotaItemBuy262 `bns:"item-buy-262" json:"item-buy-262" xml:"item-buy-262"`
	ContentQuotaItemBuy263             ContentQuotaItemBuy263 `bns:"item-buy-263" json:"item-buy-263" xml:"item-buy-263"`
	ContentQuotaItemBuy264             ContentQuotaItemBuy264 `bns:"item-buy-264" json:"item-buy-264" xml:"item-buy-264"`
	ContentQuotaItemBuy265             ContentQuotaItemBuy265 `bns:"item-buy-265" json:"item-buy-265" xml:"item-buy-265"`
	ContentQuotaItemBuy266             ContentQuotaItemBuy266 `bns:"item-buy-266" json:"item-buy-266" xml:"item-buy-266"`
	ContentQuotaItemBuy267             ContentQuotaItemBuy267 `bns:"item-buy-267" json:"item-buy-267" xml:"item-buy-267"`
	ContentQuotaItemBuy268             ContentQuotaItemBuy268 `bns:"item-buy-268" json:"item-buy-268" xml:"item-buy-268"`
	ContentQuotaItemBuy269             ContentQuotaItemBuy269 `bns:"item-buy-269" json:"item-buy-269" xml:"item-buy-269"`
	ContentQuotaItemBuy270             ContentQuotaItemBuy270 `bns:"item-buy-270" json:"item-buy-270" xml:"item-buy-270"`
	ContentQuotaItemBuy271             ContentQuotaItemBuy271 `bns:"item-buy-271" json:"item-buy-271" xml:"item-buy-271"`
	ContentQuotaItemBuy272             ContentQuotaItemBuy272 `bns:"item-buy-272" json:"item-buy-272" xml:"item-buy-272"`
	ContentQuotaItemBuy273             ContentQuotaItemBuy273 `bns:"item-buy-273" json:"item-buy-273" xml:"item-buy-273"`
	ContentQuotaItemBuy274             ContentQuotaItemBuy274 `bns:"item-buy-274" json:"item-buy-274" xml:"item-buy-274"`
	ContentQuotaItemBuy275             ContentQuotaItemBuy275 `bns:"item-buy-275" json:"item-buy-275" xml:"item-buy-275"`
	ContentQuotaItemBuy276             ContentQuotaItemBuy276 `bns:"item-buy-276" json:"item-buy-276" xml:"item-buy-276"`
	ContentQuotaItemBuy277             ContentQuotaItemBuy277 `bns:"item-buy-277" json:"item-buy-277" xml:"item-buy-277"`
	ContentQuotaItemBuy278             ContentQuotaItemBuy278 `bns:"item-buy-278" json:"item-buy-278" xml:"item-buy-278"`
	ContentQuotaItemBuy279             ContentQuotaItemBuy279 `bns:"item-buy-279" json:"item-buy-279" xml:"item-buy-279"`
	ContentQuotaItemBuy280             ContentQuotaItemBuy280 `bns:"item-buy-280" json:"item-buy-280" xml:"item-buy-280"`
	ContentQuotaItemBuy281             ContentQuotaItemBuy281 `bns:"item-buy-281" json:"item-buy-281" xml:"item-buy-281"`
	ContentQuotaItemBuy282             ContentQuotaItemBuy282 `bns:"item-buy-282" json:"item-buy-282" xml:"item-buy-282"`
	ContentQuotaItemBuy283             ContentQuotaItemBuy283 `bns:"item-buy-283" json:"item-buy-283" xml:"item-buy-283"`
	ContentQuotaItemBuy284             ContentQuotaItemBuy284 `bns:"item-buy-284" json:"item-buy-284" xml:"item-buy-284"`
	ContentQuotaItemBuy285             ContentQuotaItemBuy285 `bns:"item-buy-285" json:"item-buy-285" xml:"item-buy-285"`
	ContentQuotaItemBuy286             ContentQuotaItemBuy286 `bns:"item-buy-286" json:"item-buy-286" xml:"item-buy-286"`
	ContentQuotaItemBuy287             ContentQuotaItemBuy287 `bns:"item-buy-287" json:"item-buy-287" xml:"item-buy-287"`
	ContentQuotaItemBuy288             ContentQuotaItemBuy288 `bns:"item-buy-288" json:"item-buy-288" xml:"item-buy-288"`
	ContentQuotaItemBuy289             ContentQuotaItemBuy289 `bns:"item-buy-289" json:"item-buy-289" xml:"item-buy-289"`
	ContentQuotaItemBuy290             ContentQuotaItemBuy290 `bns:"item-buy-290" json:"item-buy-290" xml:"item-buy-290"`
	ContentQuotaItemBuy291             ContentQuotaItemBuy291 `bns:"item-buy-291" json:"item-buy-291" xml:"item-buy-291"`
	ContentQuotaItemBuy292             ContentQuotaItemBuy292 `bns:"item-buy-292" json:"item-buy-292" xml:"item-buy-292"`
	ContentQuotaItemBuy293             ContentQuotaItemBuy293 `bns:"item-buy-293" json:"item-buy-293" xml:"item-buy-293"`
	ContentQuotaItemBuy294             ContentQuotaItemBuy294 `bns:"item-buy-294" json:"item-buy-294" xml:"item-buy-294"`
	ContentQuotaItemBuy295             ContentQuotaItemBuy295 `bns:"item-buy-295" json:"item-buy-295" xml:"item-buy-295"`
	ContentQuotaItemBuy296             ContentQuotaItemBuy296 `bns:"item-buy-296" json:"item-buy-296" xml:"item-buy-296"`
	ContentQuotaItemBuy297             ContentQuotaItemBuy297 `bns:"item-buy-297" json:"item-buy-297" xml:"item-buy-297"`
	ContentQuotaItemBuy298             ContentQuotaItemBuy298 `bns:"item-buy-298" json:"item-buy-298" xml:"item-buy-298"`
	ContentQuotaItemBuy299             ContentQuotaItemBuy299 `bns:"item-buy-299" json:"item-buy-299" xml:"item-buy-299"`
	ContentQuotaItemBuy300             ContentQuotaItemBuy300 `bns:"item-buy-300" json:"item-buy-300" xml:"item-buy-300"`
	ContentQuotaItemBuy301             ContentQuotaItemBuy301 `bns:"item-buy-301" json:"item-buy-301" xml:"item-buy-301"`
	ContentQuotaItemBuy302             ContentQuotaItemBuy302 `bns:"item-buy-302" json:"item-buy-302" xml:"item-buy-302"`
	ContentQuotaItemBuy303             ContentQuotaItemBuy303 `bns:"item-buy-303" json:"item-buy-303" xml:"item-buy-303"`
	ContentQuotaItemBuy304             ContentQuotaItemBuy304 `bns:"item-buy-304" json:"item-buy-304" xml:"item-buy-304"`
	ContentQuotaItemBuy305             ContentQuotaItemBuy305 `bns:"item-buy-305" json:"item-buy-305" xml:"item-buy-305"`
	ContentQuotaItemBuy306             ContentQuotaItemBuy306 `bns:"item-buy-306" json:"item-buy-306" xml:"item-buy-306"`
	ContentQuotaItemBuy307             ContentQuotaItemBuy307 `bns:"item-buy-307" json:"item-buy-307" xml:"item-buy-307"`
	ContentQuotaItemBuy308             ContentQuotaItemBuy308 `bns:"item-buy-308" json:"item-buy-308" xml:"item-buy-308"`
	ContentQuotaItemBuy309             ContentQuotaItemBuy309 `bns:"item-buy-309" json:"item-buy-309" xml:"item-buy-309"`
	ContentQuotaItemBuy310             ContentQuotaItemBuy310 `bns:"item-buy-310" json:"item-buy-310" xml:"item-buy-310"`
	ContentQuotaItemBuy311             ContentQuotaItemBuy311 `bns:"item-buy-311" json:"item-buy-311" xml:"item-buy-311"`
	ContentQuotaItemBuy312             ContentQuotaItemBuy312 `bns:"item-buy-312" json:"item-buy-312" xml:"item-buy-312"`
	ContentQuotaItemBuy313             ContentQuotaItemBuy313 `bns:"item-buy-313" json:"item-buy-313" xml:"item-buy-313"`
	ContentQuotaItemBuy314             ContentQuotaItemBuy314 `bns:"item-buy-314" json:"item-buy-314" xml:"item-buy-314"`
	ContentQuotaItemBuy315             ContentQuotaItemBuy315 `bns:"item-buy-315" json:"item-buy-315" xml:"item-buy-315"`
	ContentQuotaItemBuy316             ContentQuotaItemBuy316 `bns:"item-buy-316" json:"item-buy-316" xml:"item-buy-316"`
	ContentQuotaItemBuy317             ContentQuotaItemBuy317 `bns:"item-buy-317" json:"item-buy-317" xml:"item-buy-317"`
	ContentQuotaItemBuy318             ContentQuotaItemBuy318 `bns:"item-buy-318" json:"item-buy-318" xml:"item-buy-318"`
	ContentQuotaItemBuy319             ContentQuotaItemBuy319 `bns:"item-buy-319" json:"item-buy-319" xml:"item-buy-319"`
	ContentQuotaItemBuy320             ContentQuotaItemBuy320 `bns:"item-buy-320" json:"item-buy-320" xml:"item-buy-320"`
	ContentQuotaItemBuy321             ContentQuotaItemBuy321 `bns:"item-buy-321" json:"item-buy-321" xml:"item-buy-321"`
	ContentQuotaItemBuy322             ContentQuotaItemBuy322 `bns:"item-buy-322" json:"item-buy-322" xml:"item-buy-322"`
	ContentQuotaItemBuy323             ContentQuotaItemBuy323 `bns:"item-buy-323" json:"item-buy-323" xml:"item-buy-323"`
	ContentQuotaItemBuy324             ContentQuotaItemBuy324 `bns:"item-buy-324" json:"item-buy-324" xml:"item-buy-324"`
	ContentQuotaItemBuy325             ContentQuotaItemBuy325 `bns:"item-buy-325" json:"item-buy-325" xml:"item-buy-325"`
	ContentQuotaItemBuy326             ContentQuotaItemBuy326 `bns:"item-buy-326" json:"item-buy-326" xml:"item-buy-326"`
	ContentQuotaItemBuy327             ContentQuotaItemBuy327 `bns:"item-buy-327" json:"item-buy-327" xml:"item-buy-327"`
	ContentQuotaItemBuy328             ContentQuotaItemBuy328 `bns:"item-buy-328" json:"item-buy-328" xml:"item-buy-328"`
	ContentQuotaItemBuy329             ContentQuotaItemBuy329 `bns:"item-buy-329" json:"item-buy-329" xml:"item-buy-329"`
	ContentQuotaItemBuy330             ContentQuotaItemBuy330 `bns:"item-buy-330" json:"item-buy-330" xml:"item-buy-330"`
	ContentQuotaItemBuy331             ContentQuotaItemBuy331 `bns:"item-buy-331" json:"item-buy-331" xml:"item-buy-331"`
	ContentQuotaItemBuy332             ContentQuotaItemBuy332 `bns:"item-buy-332" json:"item-buy-332" xml:"item-buy-332"`
	ContentQuotaItemBuy333             ContentQuotaItemBuy333 `bns:"item-buy-333" json:"item-buy-333" xml:"item-buy-333"`
	ContentQuotaItemBuy334             ContentQuotaItemBuy334 `bns:"item-buy-334" json:"item-buy-334" xml:"item-buy-334"`
	ContentQuotaItemBuy335             ContentQuotaItemBuy335 `bns:"item-buy-335" json:"item-buy-335" xml:"item-buy-335"`
	ContentQuotaItemBuy336             ContentQuotaItemBuy336 `bns:"item-buy-336" json:"item-buy-336" xml:"item-buy-336"`
	ContentQuotaItemBuy337             ContentQuotaItemBuy337 `bns:"item-buy-337" json:"item-buy-337" xml:"item-buy-337"`
	ContentQuotaItemBuy338             ContentQuotaItemBuy338 `bns:"item-buy-338" json:"item-buy-338" xml:"item-buy-338"`
	ContentQuotaItemBuy339             ContentQuotaItemBuy339 `bns:"item-buy-339" json:"item-buy-339" xml:"item-buy-339"`
	ContentQuotaItemBuy340             ContentQuotaItemBuy340 `bns:"item-buy-340" json:"item-buy-340" xml:"item-buy-340"`
	ContentQuotaItemBuy341             ContentQuotaItemBuy341 `bns:"item-buy-341" json:"item-buy-341" xml:"item-buy-341"`
	ContentQuotaItemBuy342             ContentQuotaItemBuy342 `bns:"item-buy-342" json:"item-buy-342" xml:"item-buy-342"`
	ContentQuotaItemBuy343             ContentQuotaItemBuy343 `bns:"item-buy-343" json:"item-buy-343" xml:"item-buy-343"`
	ContentQuotaItemBuy344             ContentQuotaItemBuy344 `bns:"item-buy-344" json:"item-buy-344" xml:"item-buy-344"`
	ContentQuotaItemBuy345             ContentQuotaItemBuy345 `bns:"item-buy-345" json:"item-buy-345" xml:"item-buy-345"`
	ContentQuotaItemBuy346             ContentQuotaItemBuy346 `bns:"item-buy-346" json:"item-buy-346" xml:"item-buy-346"`
	ContentQuotaItemBuy347             ContentQuotaItemBuy347 `bns:"item-buy-347" json:"item-buy-347" xml:"item-buy-347"`
	ContentQuotaItemBuy348             ContentQuotaItemBuy348 `bns:"item-buy-348" json:"item-buy-348" xml:"item-buy-348"`
	ContentQuotaItemBuy349             ContentQuotaItemBuy349 `bns:"item-buy-349" json:"item-buy-349" xml:"item-buy-349"`
	ContentQuotaItemBuy350             ContentQuotaItemBuy350 `bns:"item-buy-350" json:"item-buy-350" xml:"item-buy-350"`
	ContentQuotaItemBuy351             ContentQuotaItemBuy351 `bns:"item-buy-351" json:"item-buy-351" xml:"item-buy-351"`
	ContentQuotaItemBuy352             ContentQuotaItemBuy352 `bns:"item-buy-352" json:"item-buy-352" xml:"item-buy-352"`
	ContentQuotaItemBuy353             ContentQuotaItemBuy353 `bns:"item-buy-353" json:"item-buy-353" xml:"item-buy-353"`
	ContentQuotaItemBuy354             ContentQuotaItemBuy354 `bns:"item-buy-354" json:"item-buy-354" xml:"item-buy-354"`
	ContentQuotaItemBuy355             ContentQuotaItemBuy355 `bns:"item-buy-355" json:"item-buy-355" xml:"item-buy-355"`
	ContentQuotaItemBuy356             ContentQuotaItemBuy356 `bns:"item-buy-356" json:"item-buy-356" xml:"item-buy-356"`
	ContentQuotaItemBuy357             ContentQuotaItemBuy357 `bns:"item-buy-357" json:"item-buy-357" xml:"item-buy-357"`
	ContentQuotaItemBuy358             ContentQuotaItemBuy358 `bns:"item-buy-358" json:"item-buy-358" xml:"item-buy-358"`
	ContentQuotaItemBuy359             ContentQuotaItemBuy359 `bns:"item-buy-359" json:"item-buy-359" xml:"item-buy-359"`
	ContentQuotaItemBuy360             ContentQuotaItemBuy360 `bns:"item-buy-360" json:"item-buy-360" xml:"item-buy-360"`
	ContentQuotaItemBuy361             ContentQuotaItemBuy361 `bns:"item-buy-361" json:"item-buy-361" xml:"item-buy-361"`
	ContentQuotaItemBuy362             ContentQuotaItemBuy362 `bns:"item-buy-362" json:"item-buy-362" xml:"item-buy-362"`
	ContentQuotaItemBuy363             ContentQuotaItemBuy363 `bns:"item-buy-363" json:"item-buy-363" xml:"item-buy-363"`
	ContentQuotaItemBuy364             ContentQuotaItemBuy364 `bns:"item-buy-364" json:"item-buy-364" xml:"item-buy-364"`
	ContentQuotaItemBuy365             ContentQuotaItemBuy365 `bns:"item-buy-365" json:"item-buy-365" xml:"item-buy-365"`
	ContentQuotaItemBuy366             ContentQuotaItemBuy366 `bns:"item-buy-366" json:"item-buy-366" xml:"item-buy-366"`
	ContentQuotaItemBuy367             ContentQuotaItemBuy367 `bns:"item-buy-367" json:"item-buy-367" xml:"item-buy-367"`
	ContentQuotaItemBuy368             ContentQuotaItemBuy368 `bns:"item-buy-368" json:"item-buy-368" xml:"item-buy-368"`
	ContentQuotaItemBuy369             ContentQuotaItemBuy369 `bns:"item-buy-369" json:"item-buy-369" xml:"item-buy-369"`
	ContentQuotaItemBuy370             ContentQuotaItemBuy370 `bns:"item-buy-370" json:"item-buy-370" xml:"item-buy-370"`
	ContentQuotaItemBuy371             ContentQuotaItemBuy371 `bns:"item-buy-371" json:"item-buy-371" xml:"item-buy-371"`
	ContentQuotaItemBuy372             ContentQuotaItemBuy372 `bns:"item-buy-372" json:"item-buy-372" xml:"item-buy-372"`
	ContentQuotaItemBuy373             ContentQuotaItemBuy373 `bns:"item-buy-373" json:"item-buy-373" xml:"item-buy-373"`
	ContentQuotaItemBuy374             ContentQuotaItemBuy374 `bns:"item-buy-374" json:"item-buy-374" xml:"item-buy-374"`
	ContentQuotaItemBuy375             ContentQuotaItemBuy375 `bns:"item-buy-375" json:"item-buy-375" xml:"item-buy-375"`
	ContentQuotaItemBuy376             ContentQuotaItemBuy376 `bns:"item-buy-376" json:"item-buy-376" xml:"item-buy-376"`
	ContentQuotaItemBuy377             ContentQuotaItemBuy377 `bns:"item-buy-377" json:"item-buy-377" xml:"item-buy-377"`
	ContentQuotaItemBuy378             ContentQuotaItemBuy378 `bns:"item-buy-378" json:"item-buy-378" xml:"item-buy-378"`
	ContentQuotaItemBuy379             ContentQuotaItemBuy379 `bns:"item-buy-379" json:"item-buy-379" xml:"item-buy-379"`
	ContentQuotaItemBuy380             ContentQuotaItemBuy380 `bns:"item-buy-380" json:"item-buy-380" xml:"item-buy-380"`
	ContentQuotaItemBuy381             ContentQuotaItemBuy381 `bns:"item-buy-381" json:"item-buy-381" xml:"item-buy-381"`
	ContentQuotaItemBuy382             ContentQuotaItemBuy382 `bns:"item-buy-382" json:"item-buy-382" xml:"item-buy-382"`
	ContentQuotaItemBuy383             ContentQuotaItemBuy383 `bns:"item-buy-383" json:"item-buy-383" xml:"item-buy-383"`
	ContentQuotaItemBuy384             ContentQuotaItemBuy384 `bns:"item-buy-384" json:"item-buy-384" xml:"item-buy-384"`
	ContentQuotaItemBuy385             ContentQuotaItemBuy385 `bns:"item-buy-385" json:"item-buy-385" xml:"item-buy-385"`
	ContentQuotaItemBuy386             ContentQuotaItemBuy386 `bns:"item-buy-386" json:"item-buy-386" xml:"item-buy-386"`
	ContentQuotaItemBuy387             ContentQuotaItemBuy387 `bns:"item-buy-387" json:"item-buy-387" xml:"item-buy-387"`
	ContentQuotaItemBuy388             ContentQuotaItemBuy388 `bns:"item-buy-388" json:"item-buy-388" xml:"item-buy-388"`
	ContentQuotaItemBuy389             ContentQuotaItemBuy389 `bns:"item-buy-389" json:"item-buy-389" xml:"item-buy-389"`
	ContentQuotaItemBuy390             ContentQuotaItemBuy390 `bns:"item-buy-390" json:"item-buy-390" xml:"item-buy-390"`
	ContentQuotaItemBuy391             ContentQuotaItemBuy391 `bns:"item-buy-391" json:"item-buy-391" xml:"item-buy-391"`
	ContentQuotaItemBuy392             ContentQuotaItemBuy392 `bns:"item-buy-392" json:"item-buy-392" xml:"item-buy-392"`
	ContentQuotaItemBuy393             ContentQuotaItemBuy393 `bns:"item-buy-393" json:"item-buy-393" xml:"item-buy-393"`
	ContentQuotaItemBuy394             ContentQuotaItemBuy394 `bns:"item-buy-394" json:"item-buy-394" xml:"item-buy-394"`
	ContentQuotaItemBuy395             ContentQuotaItemBuy395 `bns:"item-buy-395" json:"item-buy-395" xml:"item-buy-395"`
	ContentQuotaItemBuy396             ContentQuotaItemBuy396 `bns:"item-buy-396" json:"item-buy-396" xml:"item-buy-396"`
	ContentQuotaItemBuy397             ContentQuotaItemBuy397 `bns:"item-buy-397" json:"item-buy-397" xml:"item-buy-397"`
	ContentQuotaItemBuy398             ContentQuotaItemBuy398 `bns:"item-buy-398" json:"item-buy-398" xml:"item-buy-398"`
	ContentQuotaItemBuy399             ContentQuotaItemBuy399 `bns:"item-buy-399" json:"item-buy-399" xml:"item-buy-399"`
	ContentQuotaItemBuy400             ContentQuotaItemBuy400 `bns:"item-buy-400" json:"item-buy-400" xml:"item-buy-400"`
	ContentQuotaItemBuy401             ContentQuotaItemBuy401 `bns:"item-buy-401" json:"item-buy-401" xml:"item-buy-401"`
	ContentQuotaItemBuy402             ContentQuotaItemBuy402 `bns:"item-buy-402" json:"item-buy-402" xml:"item-buy-402"`
	ContentQuotaItemBuy403             ContentQuotaItemBuy403 `bns:"item-buy-403" json:"item-buy-403" xml:"item-buy-403"`
	ContentQuotaItemBuy404             ContentQuotaItemBuy404 `bns:"item-buy-404" json:"item-buy-404" xml:"item-buy-404"`
	ContentQuotaItemBuy405             ContentQuotaItemBuy405 `bns:"item-buy-405" json:"item-buy-405" xml:"item-buy-405"`
	ContentQuotaItemBuy406             ContentQuotaItemBuy406 `bns:"item-buy-406" json:"item-buy-406" xml:"item-buy-406"`
	ContentQuotaItemBuy407             ContentQuotaItemBuy407 `bns:"item-buy-407" json:"item-buy-407" xml:"item-buy-407"`
	ContentQuotaItemBuy408             ContentQuotaItemBuy408 `bns:"item-buy-408" json:"item-buy-408" xml:"item-buy-408"`
	ContentQuotaItemBuy409             ContentQuotaItemBuy409 `bns:"item-buy-409" json:"item-buy-409" xml:"item-buy-409"`
	ContentQuotaItemBuy410             ContentQuotaItemBuy410 `bns:"item-buy-410" json:"item-buy-410" xml:"item-buy-410"`
	ContentQuotaItemBuy411             ContentQuotaItemBuy411 `bns:"item-buy-411" json:"item-buy-411" xml:"item-buy-411"`
	ContentQuotaItemBuy412             ContentQuotaItemBuy412 `bns:"item-buy-412" json:"item-buy-412" xml:"item-buy-412"`
	ContentQuotaItemBuy413             ContentQuotaItemBuy413 `bns:"item-buy-413" json:"item-buy-413" xml:"item-buy-413"`
	ContentQuotaItemBuy414             ContentQuotaItemBuy414 `bns:"item-buy-414" json:"item-buy-414" xml:"item-buy-414"`
	ContentQuotaItemBuy415             ContentQuotaItemBuy415 `bns:"item-buy-415" json:"item-buy-415" xml:"item-buy-415"`
	ContentQuotaItemBuy416             ContentQuotaItemBuy416 `bns:"item-buy-416" json:"item-buy-416" xml:"item-buy-416"`
	ContentQuotaItemBuy417             ContentQuotaItemBuy417 `bns:"item-buy-417" json:"item-buy-417" xml:"item-buy-417"`
	ContentQuotaItemBuy418             ContentQuotaItemBuy418 `bns:"item-buy-418" json:"item-buy-418" xml:"item-buy-418"`
	ContentQuotaItemBuy419             ContentQuotaItemBuy419 `bns:"item-buy-419" json:"item-buy-419" xml:"item-buy-419"`
	ContentQuotaItemBuy420             ContentQuotaItemBuy420 `bns:"item-buy-420" json:"item-buy-420" xml:"item-buy-420"`
	ContentQuotaItemBuy421             ContentQuotaItemBuy421 `bns:"item-buy-421" json:"item-buy-421" xml:"item-buy-421"`
	ContentQuotaItemBuy422             ContentQuotaItemBuy422 `bns:"item-buy-422" json:"item-buy-422" xml:"item-buy-422"`
	ContentQuotaItemBuy423             ContentQuotaItemBuy423 `bns:"item-buy-423" json:"item-buy-423" xml:"item-buy-423"`
	ContentQuotaItemBuy424             ContentQuotaItemBuy424 `bns:"item-buy-424" json:"item-buy-424" xml:"item-buy-424"`
	ContentQuotaItemBuy425             ContentQuotaItemBuy425 `bns:"item-buy-425" json:"item-buy-425" xml:"item-buy-425"`
	ContentQuotaItemBuy426             ContentQuotaItemBuy426 `bns:"item-buy-426" json:"item-buy-426" xml:"item-buy-426"`
	ContentQuotaItemBuy427             ContentQuotaItemBuy427 `bns:"item-buy-427" json:"item-buy-427" xml:"item-buy-427"`
	ContentQuotaItemBuy428             ContentQuotaItemBuy428 `bns:"item-buy-428" json:"item-buy-428" xml:"item-buy-428"`
	ContentQuotaItemBuy429             ContentQuotaItemBuy429 `bns:"item-buy-429" json:"item-buy-429" xml:"item-buy-429"`
	ContentQuotaItemBuy430             ContentQuotaItemBuy430 `bns:"item-buy-430" json:"item-buy-430" xml:"item-buy-430"`
	ContentQuotaItemBuy431             ContentQuotaItemBuy431 `bns:"item-buy-431" json:"item-buy-431" xml:"item-buy-431"`
	ContentQuotaItemBuy432             ContentQuotaItemBuy432 `bns:"item-buy-432" json:"item-buy-432" xml:"item-buy-432"`
	ContentQuotaItemBuy433             ContentQuotaItemBuy433 `bns:"item-buy-433" json:"item-buy-433" xml:"item-buy-433"`
	ContentQuotaItemBuy434             ContentQuotaItemBuy434 `bns:"item-buy-434" json:"item-buy-434" xml:"item-buy-434"`
	ContentQuotaItemBuy435             ContentQuotaItemBuy435 `bns:"item-buy-435" json:"item-buy-435" xml:"item-buy-435"`
	ContentQuotaItemBuy436             ContentQuotaItemBuy436 `bns:"item-buy-436" json:"item-buy-436" xml:"item-buy-436"`
	ContentQuotaItemBuy437             ContentQuotaItemBuy437 `bns:"item-buy-437" json:"item-buy-437" xml:"item-buy-437"`
	ContentQuotaItemBuy438             ContentQuotaItemBuy438 `bns:"item-buy-438" json:"item-buy-438" xml:"item-buy-438"`
	ContentQuotaItemBuy439             ContentQuotaItemBuy439 `bns:"item-buy-439" json:"item-buy-439" xml:"item-buy-439"`
	ContentQuotaItemBuy440             ContentQuotaItemBuy440 `bns:"item-buy-440" json:"item-buy-440" xml:"item-buy-440"`
	ContentQuotaItemBuy441             ContentQuotaItemBuy441 `bns:"item-buy-441" json:"item-buy-441" xml:"item-buy-441"`
	ContentQuotaItemBuy442             ContentQuotaItemBuy442 `bns:"item-buy-442" json:"item-buy-442" xml:"item-buy-442"`
	ContentQuotaItemBuy443             ContentQuotaItemBuy443 `bns:"item-buy-443" json:"item-buy-443" xml:"item-buy-443"`
	ContentQuotaItemBuy444             ContentQuotaItemBuy444 `bns:"item-buy-444" json:"item-buy-444" xml:"item-buy-444"`
	ContentQuotaItemBuy445             ContentQuotaItemBuy445 `bns:"item-buy-445" json:"item-buy-445" xml:"item-buy-445"`
	ContentQuotaItemBuy446             ContentQuotaItemBuy446 `bns:"item-buy-446" json:"item-buy-446" xml:"item-buy-446"`
	ContentQuotaItemBuy447             ContentQuotaItemBuy447 `bns:"item-buy-447" json:"item-buy-447" xml:"item-buy-447"`
	ContentQuotaItemBuy448             ContentQuotaItemBuy448 `bns:"item-buy-448" json:"item-buy-448" xml:"item-buy-448"`
	ContentQuotaItemBuy449             ContentQuotaItemBuy449 `bns:"item-buy-449" json:"item-buy-449" xml:"item-buy-449"`
	ContentQuotaItemBuy450             ContentQuotaItemBuy450 `bns:"item-buy-450" json:"item-buy-450" xml:"item-buy-450"`
	ContentQuotaItemBuy451             ContentQuotaItemBuy451 `bns:"item-buy-451" json:"item-buy-451" xml:"item-buy-451"`
	ContentQuotaItemBuy452             ContentQuotaItemBuy452 `bns:"item-buy-452" json:"item-buy-452" xml:"item-buy-452"`
	ContentQuotaItemBuy453             ContentQuotaItemBuy453 `bns:"item-buy-453" json:"item-buy-453" xml:"item-buy-453"`
	ContentQuotaItemBuy454             ContentQuotaItemBuy454 `bns:"item-buy-454" json:"item-buy-454" xml:"item-buy-454"`
	ContentQuotaItemBuy455             ContentQuotaItemBuy455 `bns:"item-buy-455" json:"item-buy-455" xml:"item-buy-455"`
	ContentQuotaItemBuy456             ContentQuotaItemBuy456 `bns:"item-buy-456" json:"item-buy-456" xml:"item-buy-456"`
	ContentQuotaItemBuy457             ContentQuotaItemBuy457 `bns:"item-buy-457" json:"item-buy-457" xml:"item-buy-457"`
	ContentQuotaItemBuy458             ContentQuotaItemBuy458 `bns:"item-buy-458" json:"item-buy-458" xml:"item-buy-458"`
	ContentQuotaItemBuy459             ContentQuotaItemBuy459 `bns:"item-buy-459" json:"item-buy-459" xml:"item-buy-459"`
	ContentQuotaItemBuy460             ContentQuotaItemBuy460 `bns:"item-buy-460" json:"item-buy-460" xml:"item-buy-460"`
	ContentQuotaItemBuy461             ContentQuotaItemBuy461 `bns:"item-buy-461" json:"item-buy-461" xml:"item-buy-461"`
	ContentQuotaItemBuy462             ContentQuotaItemBuy462 `bns:"item-buy-462" json:"item-buy-462" xml:"item-buy-462"`
	ContentQuotaItemBuy463             ContentQuotaItemBuy463 `bns:"item-buy-463" json:"item-buy-463" xml:"item-buy-463"`
	ContentQuotaItemBuy464             ContentQuotaItemBuy464 `bns:"item-buy-464" json:"item-buy-464" xml:"item-buy-464"`
	ContentQuotaItemBuy465             ContentQuotaItemBuy465 `bns:"item-buy-465" json:"item-buy-465" xml:"item-buy-465"`
	ContentQuotaItemBuy466             ContentQuotaItemBuy466 `bns:"item-buy-466" json:"item-buy-466" xml:"item-buy-466"`
	ContentQuotaItemBuy467             ContentQuotaItemBuy467 `bns:"item-buy-467" json:"item-buy-467" xml:"item-buy-467"`
	ContentQuotaItemBuy468             ContentQuotaItemBuy468 `bns:"item-buy-468" json:"item-buy-468" xml:"item-buy-468"`
	ContentQuotaItemBuy469             ContentQuotaItemBuy469 `bns:"item-buy-469" json:"item-buy-469" xml:"item-buy-469"`
	ContentQuotaItemBuy470             ContentQuotaItemBuy470 `bns:"item-buy-470" json:"item-buy-470" xml:"item-buy-470"`
	ContentQuotaItemBuy471             ContentQuotaItemBuy471 `bns:"item-buy-471" json:"item-buy-471" xml:"item-buy-471"`
	ContentQuotaItemBuy472             ContentQuotaItemBuy472 `bns:"item-buy-472" json:"item-buy-472" xml:"item-buy-472"`
	ContentQuotaItemBuy473             ContentQuotaItemBuy473 `bns:"item-buy-473" json:"item-buy-473" xml:"item-buy-473"`
	ContentQuotaItemBuy474             ContentQuotaItemBuy474 `bns:"item-buy-474" json:"item-buy-474" xml:"item-buy-474"`
	ContentQuotaItemBuy475             ContentQuotaItemBuy475 `bns:"item-buy-475" json:"item-buy-475" xml:"item-buy-475"`
	ContentQuotaItemBuy476             ContentQuotaItemBuy476 `bns:"item-buy-476" json:"item-buy-476" xml:"item-buy-476"`
	ContentQuotaItemBuy477             ContentQuotaItemBuy477 `bns:"item-buy-477" json:"item-buy-477" xml:"item-buy-477"`
	ContentQuotaItemBuy478             ContentQuotaItemBuy478 `bns:"item-buy-478" json:"item-buy-478" xml:"item-buy-478"`
	ContentQuotaItemBuy479             ContentQuotaItemBuy479 `bns:"item-buy-479" json:"item-buy-479" xml:"item-buy-479"`
	ContentQuotaItemBuy480             ContentQuotaItemBuy480 `bns:"item-buy-480" json:"item-buy-480" xml:"item-buy-480"`
	ContentQuotaItemBuy481             ContentQuotaItemBuy481 `bns:"item-buy-481" json:"item-buy-481" xml:"item-buy-481"`
	ContentQuotaItemBuy482             ContentQuotaItemBuy482 `bns:"item-buy-482" json:"item-buy-482" xml:"item-buy-482"`
	ContentQuotaItemBuy483             ContentQuotaItemBuy483 `bns:"item-buy-483" json:"item-buy-483" xml:"item-buy-483"`
	ContentQuotaItemBuy484             ContentQuotaItemBuy484 `bns:"item-buy-484" json:"item-buy-484" xml:"item-buy-484"`
	ContentQuotaItemBuy485             ContentQuotaItemBuy485 `bns:"item-buy-485" json:"item-buy-485" xml:"item-buy-485"`
	ContentQuotaItemBuy486             ContentQuotaItemBuy486 `bns:"item-buy-486" json:"item-buy-486" xml:"item-buy-486"`
	ContentQuotaItemBuy487             ContentQuotaItemBuy487 `bns:"item-buy-487" json:"item-buy-487" xml:"item-buy-487"`
	ContentQuotaItemBuy488             ContentQuotaItemBuy488 `bns:"item-buy-488" json:"item-buy-488" xml:"item-buy-488"`
	ContentQuotaItemBuy489             ContentQuotaItemBuy489 `bns:"item-buy-489" json:"item-buy-489" xml:"item-buy-489"`
	ContentQuotaItemBuy490             ContentQuotaItemBuy490 `bns:"item-buy-490" json:"item-buy-490" xml:"item-buy-490"`
	ContentQuotaItemBuy491             ContentQuotaItemBuy491 `bns:"item-buy-491" json:"item-buy-491" xml:"item-buy-491"`
	ContentQuotaItemBuy492             ContentQuotaItemBuy492 `bns:"item-buy-492" json:"item-buy-492" xml:"item-buy-492"`
	ContentQuotaItemBuy493             ContentQuotaItemBuy493 `bns:"item-buy-493" json:"item-buy-493" xml:"item-buy-493"`
	ContentQuotaItemBuy494             ContentQuotaItemBuy494 `bns:"item-buy-494" json:"item-buy-494" xml:"item-buy-494"`
	ContentQuotaItemBuy495             ContentQuotaItemBuy495 `bns:"item-buy-495" json:"item-buy-495" xml:"item-buy-495"`
	ContentQuotaItemBuy496             ContentQuotaItemBuy496 `bns:"item-buy-496" json:"item-buy-496" xml:"item-buy-496"`
	ContentQuotaItemBuy497             ContentQuotaItemBuy497 `bns:"item-buy-497" json:"item-buy-497" xml:"item-buy-497"`
	ContentQuotaItemBuy498             ContentQuotaItemBuy498 `bns:"item-buy-498" json:"item-buy-498" xml:"item-buy-498"`
	ContentQuotaItemBuy499             ContentQuotaItemBuy499 `bns:"item-buy-499" json:"item-buy-499" xml:"item-buy-499"`
	ContentQuotaItemBuy500             ContentQuotaItemBuy500 `bns:"item-buy-500" json:"item-buy-500" xml:"item-buy-500"`
	ContentQuotaItemBuy501             ContentQuotaItemBuy501 `bns:"item-buy-501" json:"item-buy-501" xml:"item-buy-501"`
	ContentQuotaItemBuy502             ContentQuotaItemBuy502 `bns:"item-buy-502" json:"item-buy-502" xml:"item-buy-502"`
	ContentQuotaItemBuy503             ContentQuotaItemBuy503 `bns:"item-buy-503" json:"item-buy-503" xml:"item-buy-503"`
	ContentQuotaItemBuy504             ContentQuotaItemBuy504 `bns:"item-buy-504" json:"item-buy-504" xml:"item-buy-504"`
	ContentQuotaItemBuy505             ContentQuotaItemBuy505 `bns:"item-buy-505" json:"item-buy-505" xml:"item-buy-505"`
	ContentQuotaItemBuy506             ContentQuotaItemBuy506 `bns:"item-buy-506" json:"item-buy-506" xml:"item-buy-506"`
	ContentQuotaItemBuy507             ContentQuotaItemBuy507 `bns:"item-buy-507" json:"item-buy-507" xml:"item-buy-507"`
	ContentQuotaItemBuy508             ContentQuotaItemBuy508 `bns:"item-buy-508" json:"item-buy-508" xml:"item-buy-508"`
	ContentQuotaItemBuy509             ContentQuotaItemBuy509 `bns:"item-buy-509" json:"item-buy-509" xml:"item-buy-509"`
	ContentQuotaItemBuy510             ContentQuotaItemBuy510 `bns:"item-buy-510" json:"item-buy-510" xml:"item-buy-510"`
	ContentQuotaItemBuy511             ContentQuotaItemBuy511 `bns:"item-buy-511" json:"item-buy-511" xml:"item-buy-511"`
	ContentQuotaItemBuy512             ContentQuotaItemBuy512 `bns:"item-buy-512" json:"item-buy-512" xml:"item-buy-512"`
	ContentQuotaItemBuy513             ContentQuotaItemBuy513 `bns:"item-buy-513" json:"item-buy-513" xml:"item-buy-513"`
	ContentQuotaItemBuy514             ContentQuotaItemBuy514 `bns:"item-buy-514" json:"item-buy-514" xml:"item-buy-514"`
	ContentQuotaItemBuy515             ContentQuotaItemBuy515 `bns:"item-buy-515" json:"item-buy-515" xml:"item-buy-515"`
	ContentQuotaItemBuy516             ContentQuotaItemBuy516 `bns:"item-buy-516" json:"item-buy-516" xml:"item-buy-516"`
	ContentQuotaItemBuy517             ContentQuotaItemBuy517 `bns:"item-buy-517" json:"item-buy-517" xml:"item-buy-517"`
	ContentQuotaItemBuy518             ContentQuotaItemBuy518 `bns:"item-buy-518" json:"item-buy-518" xml:"item-buy-518"`
	ContentQuotaItemBuy519             ContentQuotaItemBuy519 `bns:"item-buy-519" json:"item-buy-519" xml:"item-buy-519"`
	ContentQuotaItemBuy520             ContentQuotaItemBuy520 `bns:"item-buy-520" json:"item-buy-520" xml:"item-buy-520"`
	ContentQuotaItemBuy521             ContentQuotaItemBuy521 `bns:"item-buy-521" json:"item-buy-521" xml:"item-buy-521"`
	ContentQuotaItemBuy522             ContentQuotaItemBuy522 `bns:"item-buy-522" json:"item-buy-522" xml:"item-buy-522"`
	ContentQuotaItemBuy523             ContentQuotaItemBuy523 `bns:"item-buy-523" json:"item-buy-523" xml:"item-buy-523"`
	ContentQuotaItemBuy524             ContentQuotaItemBuy524 `bns:"item-buy-524" json:"item-buy-524" xml:"item-buy-524"`
	ContentQuotaItemBuy525             ContentQuotaItemBuy525 `bns:"item-buy-525" json:"item-buy-525" xml:"item-buy-525"`
	ContentQuotaItemBuy526             ContentQuotaItemBuy526 `bns:"item-buy-526" json:"item-buy-526" xml:"item-buy-526"`
	ContentQuotaItemBuy527             ContentQuotaItemBuy527 `bns:"item-buy-527" json:"item-buy-527" xml:"item-buy-527"`
	ContentQuotaItemBuy528             ContentQuotaItemBuy528 `bns:"item-buy-528" json:"item-buy-528" xml:"item-buy-528"`
	ContentQuotaItemBuy529             ContentQuotaItemBuy529 `bns:"item-buy-529" json:"item-buy-529" xml:"item-buy-529"`
	ContentQuotaItemBuy530             ContentQuotaItemBuy530 `bns:"item-buy-530" json:"item-buy-530" xml:"item-buy-530"`
	ContentQuotaItemBuy531             ContentQuotaItemBuy531 `bns:"item-buy-531" json:"item-buy-531" xml:"item-buy-531"`
	ContentQuotaItemBuy532             ContentQuotaItemBuy532 `bns:"item-buy-532" json:"item-buy-532" xml:"item-buy-532"`
	ContentQuotaItemBuy533             ContentQuotaItemBuy533 `bns:"item-buy-533" json:"item-buy-533" xml:"item-buy-533"`
	ContentQuotaItemBuy534             ContentQuotaItemBuy534 `bns:"item-buy-534" json:"item-buy-534" xml:"item-buy-534"`
	ContentQuotaItemBuy535             ContentQuotaItemBuy535 `bns:"item-buy-535" json:"item-buy-535" xml:"item-buy-535"`
	ContentQuotaItemBuy536             ContentQuotaItemBuy536 `bns:"item-buy-536" json:"item-buy-536" xml:"item-buy-536"`
	ContentQuotaItemBuy537             ContentQuotaItemBuy537 `bns:"item-buy-537" json:"item-buy-537" xml:"item-buy-537"`
	ContentQuotaItemBuy538             ContentQuotaItemBuy538 `bns:"item-buy-538" json:"item-buy-538" xml:"item-buy-538"`
	ContentQuotaItemBuy539             ContentQuotaItemBuy539 `bns:"item-buy-539" json:"item-buy-539" xml:"item-buy-539"`
	ContentQuotaItemBuy540             ContentQuotaItemBuy540 `bns:"item-buy-540" json:"item-buy-540" xml:"item-buy-540"`
	ContentQuotaItemBuy541             ContentQuotaItemBuy541 `bns:"item-buy-541" json:"item-buy-541" xml:"item-buy-541"`
	ContentQuotaItemBuy542             ContentQuotaItemBuy542 `bns:"item-buy-542" json:"item-buy-542" xml:"item-buy-542"`
	ContentQuotaItemBuy543             ContentQuotaItemBuy543 `bns:"item-buy-543" json:"item-buy-543" xml:"item-buy-543"`
	ContentQuotaItemBuy544             ContentQuotaItemBuy544 `bns:"item-buy-544" json:"item-buy-544" xml:"item-buy-544"`
	ContentQuotaItemBuy545             ContentQuotaItemBuy545 `bns:"item-buy-545" json:"item-buy-545" xml:"item-buy-545"`
	ContentQuotaItemBuy546             ContentQuotaItemBuy546 `bns:"item-buy-546" json:"item-buy-546" xml:"item-buy-546"`
	ContentQuotaItemBuy547             ContentQuotaItemBuy547 `bns:"item-buy-547" json:"item-buy-547" xml:"item-buy-547"`
	ContentQuotaItemBuy548             ContentQuotaItemBuy548 `bns:"item-buy-548" json:"item-buy-548" xml:"item-buy-548"`
	ContentQuotaItemBuy549             ContentQuotaItemBuy549 `bns:"item-buy-549" json:"item-buy-549" xml:"item-buy-549"`
	ContentQuotaItemBuy550             ContentQuotaItemBuy550 `bns:"item-buy-550" json:"item-buy-550" xml:"item-buy-550"`
	ContentQuotaItemBuy551             ContentQuotaItemBuy551 `bns:"item-buy-551" json:"item-buy-551" xml:"item-buy-551"`
	ContentQuotaItemBuy552             ContentQuotaItemBuy552 `bns:"item-buy-552" json:"item-buy-552" xml:"item-buy-552"`
	ContentQuotaItemBuy553             ContentQuotaItemBuy553 `bns:"item-buy-553" json:"item-buy-553" xml:"item-buy-553"`
	ContentQuotaItemBuy554             ContentQuotaItemBuy554 `bns:"item-buy-554" json:"item-buy-554" xml:"item-buy-554"`
	ContentQuotaItemBuy555             ContentQuotaItemBuy555 `bns:"item-buy-555" json:"item-buy-555" xml:"item-buy-555"`
	ContentQuotaItemBuy556             ContentQuotaItemBuy556 `bns:"item-buy-556" json:"item-buy-556" xml:"item-buy-556"`
	ContentQuotaItemBuy557             ContentQuotaItemBuy557 `bns:"item-buy-557" json:"item-buy-557" xml:"item-buy-557"`
	ContentQuotaItemBuy558             ContentQuotaItemBuy558 `bns:"item-buy-558" json:"item-buy-558" xml:"item-buy-558"`
	ContentQuotaItemBuy559             ContentQuotaItemBuy559 `bns:"item-buy-559" json:"item-buy-559" xml:"item-buy-559"`
	ContentQuotaItemBuy560             ContentQuotaItemBuy560 `bns:"item-buy-560" json:"item-buy-560" xml:"item-buy-560"`
	ContentQuotaItemBuy561             ContentQuotaItemBuy561 `bns:"item-buy-561" json:"item-buy-561" xml:"item-buy-561"`
	ContentQuotaItemBuy562             ContentQuotaItemBuy562 `bns:"item-buy-562" json:"item-buy-562" xml:"item-buy-562"`
	ContentQuotaItemBuy563             ContentQuotaItemBuy563 `bns:"item-buy-563" json:"item-buy-563" xml:"item-buy-563"`
	ContentQuotaItemBuy564             ContentQuotaItemBuy564 `bns:"item-buy-564" json:"item-buy-564" xml:"item-buy-564"`
	ContentQuotaItemBuy565             ContentQuotaItemBuy565 `bns:"item-buy-565" json:"item-buy-565" xml:"item-buy-565"`
	ContentQuotaItemBuy566             ContentQuotaItemBuy566 `bns:"item-buy-566" json:"item-buy-566" xml:"item-buy-566"`
	ContentQuotaItemBuy567             ContentQuotaItemBuy567 `bns:"item-buy-567" json:"item-buy-567" xml:"item-buy-567"`
	ContentQuotaItemBuy568             ContentQuotaItemBuy568 `bns:"item-buy-568" json:"item-buy-568" xml:"item-buy-568"`
	ContentQuotaItemBuy569             ContentQuotaItemBuy569 `bns:"item-buy-569" json:"item-buy-569" xml:"item-buy-569"`
	ContentQuotaItemBuy570             ContentQuotaItemBuy570 `bns:"item-buy-570" json:"item-buy-570" xml:"item-buy-570"`
	ContentQuotaItemBuy571             ContentQuotaItemBuy571 `bns:"item-buy-571" json:"item-buy-571" xml:"item-buy-571"`
	ContentQuotaItemBuy572             ContentQuotaItemBuy572 `bns:"item-buy-572" json:"item-buy-572" xml:"item-buy-572"`
	ContentQuotaItemBuy573             ContentQuotaItemBuy573 `bns:"item-buy-573" json:"item-buy-573" xml:"item-buy-573"`
	ContentQuotaItemBuy574             ContentQuotaItemBuy574 `bns:"item-buy-574" json:"item-buy-574" xml:"item-buy-574"`
	ContentQuotaItemBuy575             ContentQuotaItemBuy575 `bns:"item-buy-575" json:"item-buy-575" xml:"item-buy-575"`
	ContentQuotaItemBuy576             ContentQuotaItemBuy576 `bns:"item-buy-576" json:"item-buy-576" xml:"item-buy-576"`
	ContentQuotaItemBuy577             ContentQuotaItemBuy577 `bns:"item-buy-577" json:"item-buy-577" xml:"item-buy-577"`
	ContentQuotaItemBuy578             ContentQuotaItemBuy578 `bns:"item-buy-578" json:"item-buy-578" xml:"item-buy-578"`
	ContentQuotaItemBuy579             ContentQuotaItemBuy579 `bns:"item-buy-579" json:"item-buy-579" xml:"item-buy-579"`
	ContentQuotaItemBuy580             ContentQuotaItemBuy580 `bns:"item-buy-580" json:"item-buy-580" xml:"item-buy-580"`
	ContentQuotaItemBuy581             ContentQuotaItemBuy581 `bns:"item-buy-581" json:"item-buy-581" xml:"item-buy-581"`
	ContentQuotaItemBuy582             ContentQuotaItemBuy582 `bns:"item-buy-582" json:"item-buy-582" xml:"item-buy-582"`
	ContentQuotaItemBuy583             ContentQuotaItemBuy583 `bns:"item-buy-583" json:"item-buy-583" xml:"item-buy-583"`
	ContentQuotaItemBuy584             ContentQuotaItemBuy584 `bns:"item-buy-584" json:"item-buy-584" xml:"item-buy-584"`
	ContentQuotaItemBuy585             ContentQuotaItemBuy585 `bns:"item-buy-585" json:"item-buy-585" xml:"item-buy-585"`
	ContentQuotaItemBuy586             ContentQuotaItemBuy586 `bns:"item-buy-586" json:"item-buy-586" xml:"item-buy-586"`
	ContentQuotaItemBuy587             ContentQuotaItemBuy587 `bns:"item-buy-587" json:"item-buy-587" xml:"item-buy-587"`
	ContentQuotaItemBuy588             ContentQuotaItemBuy588 `bns:"item-buy-588" json:"item-buy-588" xml:"item-buy-588"`
	ContentQuotaItemBuy589             ContentQuotaItemBuy589 `bns:"item-buy-589" json:"item-buy-589" xml:"item-buy-589"`
	ContentQuotaItemBuy590             ContentQuotaItemBuy590 `bns:"item-buy-590" json:"item-buy-590" xml:"item-buy-590"`
	ContentQuotaItemBuy591             ContentQuotaItemBuy591 `bns:"item-buy-591" json:"item-buy-591" xml:"item-buy-591"`
	ContentQuotaItemBuy592             ContentQuotaItemBuy592 `bns:"item-buy-592" json:"item-buy-592" xml:"item-buy-592"`
	ContentQuotaItemBuy593             ContentQuotaItemBuy593 `bns:"item-buy-593" json:"item-buy-593" xml:"item-buy-593"`
	ContentQuotaItemBuy594             ContentQuotaItemBuy594 `bns:"item-buy-594" json:"item-buy-594" xml:"item-buy-594"`
	ContentQuotaItemBuy595             ContentQuotaItemBuy595 `bns:"item-buy-595" json:"item-buy-595" xml:"item-buy-595"`
	ContentQuotaItemBuy596             ContentQuotaItemBuy596 `bns:"item-buy-596" json:"item-buy-596" xml:"item-buy-596"`
	ContentQuotaItemBuy597             ContentQuotaItemBuy597 `bns:"item-buy-597" json:"item-buy-597" xml:"item-buy-597"`
	ContentQuotaItemBuy598             ContentQuotaItemBuy598 `bns:"item-buy-598" json:"item-buy-598" xml:"item-buy-598"`
	ContentQuotaItemBuy599             ContentQuotaItemBuy599 `bns:"item-buy-599" json:"item-buy-599" xml:"item-buy-599"`
	ContentQuotaItemBuy600             ContentQuotaItemBuy600 `bns:"item-buy-600" json:"item-buy-600" xml:"item-buy-600"`
	ContentQuotaItemBuy601             ContentQuotaItemBuy601 `bns:"item-buy-601" json:"item-buy-601" xml:"item-buy-601"`
	ContentQuotaItemBuy602             ContentQuotaItemBuy602 `bns:"item-buy-602" json:"item-buy-602" xml:"item-buy-602"`
	ContentQuotaItemBuy603             ContentQuotaItemBuy603 `bns:"item-buy-603" json:"item-buy-603" xml:"item-buy-603"`
	ContentQuotaItemBuy604             ContentQuotaItemBuy604 `bns:"item-buy-604" json:"item-buy-604" xml:"item-buy-604"`
	ContentQuotaItemBuy605             ContentQuotaItemBuy605 `bns:"item-buy-605" json:"item-buy-605" xml:"item-buy-605"`
	ContentQuotaItemBuy606             ContentQuotaItemBuy606 `bns:"item-buy-606" json:"item-buy-606" xml:"item-buy-606"`
	ContentQuotaItemBuy607             ContentQuotaItemBuy607 `bns:"item-buy-607" json:"item-buy-607" xml:"item-buy-607"`
	ContentQuotaItemBuy608             ContentQuotaItemBuy608 `bns:"item-buy-608" json:"item-buy-608" xml:"item-buy-608"`
	ContentQuotaItemBuy609             ContentQuotaItemBuy609 `bns:"item-buy-609" json:"item-buy-609" xml:"item-buy-609"`
	ContentQuotaItemBuy610             ContentQuotaItemBuy610 `bns:"item-buy-610" json:"item-buy-610" xml:"item-buy-610"`
	ContentQuotaItemBuy611             ContentQuotaItemBuy611 `bns:"item-buy-611" json:"item-buy-611" xml:"item-buy-611"`
	ContentQuotaItemBuy612             ContentQuotaItemBuy612 `bns:"item-buy-612" json:"item-buy-612" xml:"item-buy-612"`
	ContentQuotaItemBuy613             ContentQuotaItemBuy613 `bns:"item-buy-613" json:"item-buy-613" xml:"item-buy-613"`
	ContentQuotaItemBuy614             ContentQuotaItemBuy614 `bns:"item-buy-614" json:"item-buy-614" xml:"item-buy-614"`
	ContentQuotaItemBuy615             ContentQuotaItemBuy615 `bns:"item-buy-615" json:"item-buy-615" xml:"item-buy-615"`
	ContentQuotaItemBuy616             ContentQuotaItemBuy616 `bns:"item-buy-616" json:"item-buy-616" xml:"item-buy-616"`
	ContentQuotaItemBuy617             ContentQuotaItemBuy617 `bns:"item-buy-617" json:"item-buy-617" xml:"item-buy-617"`
	ContentQuotaItemBuy618             ContentQuotaItemBuy618 `bns:"item-buy-618" json:"item-buy-618" xml:"item-buy-618"`
	ContentQuotaItemBuy619             ContentQuotaItemBuy619 `bns:"item-buy-619" json:"item-buy-619" xml:"item-buy-619"`
	ContentQuotaItemBuy620             ContentQuotaItemBuy620 `bns:"item-buy-620" json:"item-buy-620" xml:"item-buy-620"`
	ContentQuotaItemBuy621             ContentQuotaItemBuy621 `bns:"item-buy-621" json:"item-buy-621" xml:"item-buy-621"`
	ContentQuotaItemBuy622             ContentQuotaItemBuy622 `bns:"item-buy-622" json:"item-buy-622" xml:"item-buy-622"`
	ContentQuotaItemBuy623             ContentQuotaItemBuy623 `bns:"item-buy-623" json:"item-buy-623" xml:"item-buy-623"`
	ContentQuotaItemBuy624             ContentQuotaItemBuy624 `bns:"item-buy-624" json:"item-buy-624" xml:"item-buy-624"`
	ContentQuotaItemBuy625             ContentQuotaItemBuy625 `bns:"item-buy-625" json:"item-buy-625" xml:"item-buy-625"`
	ContentQuotaItemBuy626             ContentQuotaItemBuy626 `bns:"item-buy-626" json:"item-buy-626" xml:"item-buy-626"`
	ContentQuotaItemBuy627             ContentQuotaItemBuy627 `bns:"item-buy-627" json:"item-buy-627" xml:"item-buy-627"`
	ContentQuotaItemBuy628             ContentQuotaItemBuy628 `bns:"item-buy-628" json:"item-buy-628" xml:"item-buy-628"`
	ContentQuotaItemBuy629             ContentQuotaItemBuy629 `bns:"item-buy-629" json:"item-buy-629" xml:"item-buy-629"`
	ContentQuotaItemBuy630             ContentQuotaItemBuy630 `bns:"item-buy-630" json:"item-buy-630" xml:"item-buy-630"`
	ContentQuotaItemBuy631             ContentQuotaItemBuy631 `bns:"item-buy-631" json:"item-buy-631" xml:"item-buy-631"`
	ContentQuotaItemBuy632             ContentQuotaItemBuy632 `bns:"item-buy-632" json:"item-buy-632" xml:"item-buy-632"`
	ContentQuotaItemBuy633             ContentQuotaItemBuy633 `bns:"item-buy-633" json:"item-buy-633" xml:"item-buy-633"`
	ContentQuotaItemBuy634             ContentQuotaItemBuy634 `bns:"item-buy-634" json:"item-buy-634" xml:"item-buy-634"`
	ContentQuotaItemBuy635             ContentQuotaItemBuy635 `bns:"item-buy-635" json:"item-buy-635" xml:"item-buy-635"`
	ContentQuotaItemBuy636             ContentQuotaItemBuy636 `bns:"item-buy-636" json:"item-buy-636" xml:"item-buy-636"`
	ContentQuotaItemBuy637             ContentQuotaItemBuy637 `bns:"item-buy-637" json:"item-buy-637" xml:"item-buy-637"`
	ContentQuotaItemBuy638             ContentQuotaItemBuy638 `bns:"item-buy-638" json:"item-buy-638" xml:"item-buy-638"`
	ContentQuotaItemBuy639             ContentQuotaItemBuy639 `bns:"item-buy-639" json:"item-buy-639" xml:"item-buy-639"`
	ContentQuotaItemBuy640             ContentQuotaItemBuy640 `bns:"item-buy-640" json:"item-buy-640" xml:"item-buy-640"`
	ContentQuotaItemBuy641             ContentQuotaItemBuy641 `bns:"item-buy-641" json:"item-buy-641" xml:"item-buy-641"`
	ContentQuotaItemBuy642             ContentQuotaItemBuy642 `bns:"item-buy-642" json:"item-buy-642" xml:"item-buy-642"`
	ContentQuotaItemBuy643             ContentQuotaItemBuy643 `bns:"item-buy-643" json:"item-buy-643" xml:"item-buy-643"`
	ContentQuotaItemBuy644             ContentQuotaItemBuy644 `bns:"item-buy-644" json:"item-buy-644" xml:"item-buy-644"`
	ContentQuotaItemBuy645             ContentQuotaItemBuy645 `bns:"item-buy-645" json:"item-buy-645" xml:"item-buy-645"`
	ContentQuotaItemBuy646             ContentQuotaItemBuy646 `bns:"item-buy-646" json:"item-buy-646" xml:"item-buy-646"`
	ContentQuotaItemBuy647             ContentQuotaItemBuy647 `bns:"item-buy-647" json:"item-buy-647" xml:"item-buy-647"`
	ContentQuotaItemBuy648             ContentQuotaItemBuy648 `bns:"item-buy-648" json:"item-buy-648" xml:"item-buy-648"`
	ContentQuotaItemBuy649             ContentQuotaItemBuy649 `bns:"item-buy-649" json:"item-buy-649" xml:"item-buy-649"`
	ContentQuotaItemBuy650             ContentQuotaItemBuy650 `bns:"item-buy-650" json:"item-buy-650" xml:"item-buy-650"`
	ContentQuotaItemBuy651             ContentQuotaItemBuy651 `bns:"item-buy-651" json:"item-buy-651" xml:"item-buy-651"`
	ContentQuotaItemBuy652             ContentQuotaItemBuy652 `bns:"item-buy-652" json:"item-buy-652" xml:"item-buy-652"`
	ContentQuotaItemBuy653             ContentQuotaItemBuy653 `bns:"item-buy-653" json:"item-buy-653" xml:"item-buy-653"`
	ContentQuotaItemBuy654             ContentQuotaItemBuy654 `bns:"item-buy-654" json:"item-buy-654" xml:"item-buy-654"`
	ContentQuotaItemBuy655             ContentQuotaItemBuy655 `bns:"item-buy-655" json:"item-buy-655" xml:"item-buy-655"`
	ContentQuotaItemBuy656             ContentQuotaItemBuy656 `bns:"item-buy-656" json:"item-buy-656" xml:"item-buy-656"`
	ContentQuotaItemBuy657             ContentQuotaItemBuy657 `bns:"item-buy-657" json:"item-buy-657" xml:"item-buy-657"`
	ContentQuotaItemBuy658             ContentQuotaItemBuy658 `bns:"item-buy-658" json:"item-buy-658" xml:"item-buy-658"`
	ContentQuotaItemBuy659             ContentQuotaItemBuy659 `bns:"item-buy-659" json:"item-buy-659" xml:"item-buy-659"`
	ContentQuotaItemBuy660             ContentQuotaItemBuy660 `bns:"item-buy-660" json:"item-buy-660" xml:"item-buy-660"`
	ContentQuotaItemBuy661             ContentQuotaItemBuy661 `bns:"item-buy-661" json:"item-buy-661" xml:"item-buy-661"`
	ContentQuotaItemBuy662             ContentQuotaItemBuy662 `bns:"item-buy-662" json:"item-buy-662" xml:"item-buy-662"`
	ContentQuotaItemBuy663             ContentQuotaItemBuy663 `bns:"item-buy-663" json:"item-buy-663" xml:"item-buy-663"`
	ContentQuotaItemBuy664             ContentQuotaItemBuy664 `bns:"item-buy-664" json:"item-buy-664" xml:"item-buy-664"`
	ContentQuotaItemBuy665             ContentQuotaItemBuy665 `bns:"item-buy-665" json:"item-buy-665" xml:"item-buy-665"`
	ContentQuotaItemBuy666             ContentQuotaItemBuy666 `bns:"item-buy-666" json:"item-buy-666" xml:"item-buy-666"`
	ContentQuotaItemBuy667             ContentQuotaItemBuy667 `bns:"item-buy-667" json:"item-buy-667" xml:"item-buy-667"`
	ContentQuotaItemBuy668             ContentQuotaItemBuy668 `bns:"item-buy-668" json:"item-buy-668" xml:"item-buy-668"`
	ContentQuotaItemBuy669             ContentQuotaItemBuy669 `bns:"item-buy-669" json:"item-buy-669" xml:"item-buy-669"`
	ContentQuotaItemBuy670             ContentQuotaItemBuy670 `bns:"item-buy-670" json:"item-buy-670" xml:"item-buy-670"`
	ContentQuotaItemBuy671             ContentQuotaItemBuy671 `bns:"item-buy-671" json:"item-buy-671" xml:"item-buy-671"`
	ContentQuotaItemBuy672             ContentQuotaItemBuy672 `bns:"item-buy-672" json:"item-buy-672" xml:"item-buy-672"`
	ContentQuotaItemBuy673             ContentQuotaItemBuy673 `bns:"item-buy-673" json:"item-buy-673" xml:"item-buy-673"`
	ContentQuotaItemBuy674             ContentQuotaItemBuy674 `bns:"item-buy-674" json:"item-buy-674" xml:"item-buy-674"`
	ContentQuotaItemBuy675             ContentQuotaItemBuy675 `bns:"item-buy-675" json:"item-buy-675" xml:"item-buy-675"`
	ContentQuotaItemBuy676             ContentQuotaItemBuy676 `bns:"item-buy-676" json:"item-buy-676" xml:"item-buy-676"`
	ContentQuotaItemBuy677             ContentQuotaItemBuy677 `bns:"item-buy-677" json:"item-buy-677" xml:"item-buy-677"`
	ContentQuotaItemBuy678             ContentQuotaItemBuy678 `bns:"item-buy-678" json:"item-buy-678" xml:"item-buy-678"`
	ContentQuotaItemBuy679             ContentQuotaItemBuy679 `bns:"item-buy-679" json:"item-buy-679" xml:"item-buy-679"`
	ContentQuotaItemBuy680             ContentQuotaItemBuy680 `bns:"item-buy-680" json:"item-buy-680" xml:"item-buy-680"`
	ContentQuotaItemBuy681             ContentQuotaItemBuy681 `bns:"item-buy-681" json:"item-buy-681" xml:"item-buy-681"`
	ContentQuotaItemBuy682             ContentQuotaItemBuy682 `bns:"item-buy-682" json:"item-buy-682" xml:"item-buy-682"`
	ContentQuotaItemBuy683             ContentQuotaItemBuy683 `bns:"item-buy-683" json:"item-buy-683" xml:"item-buy-683"`
	ContentQuotaItemBuy684             ContentQuotaItemBuy684 `bns:"item-buy-684" json:"item-buy-684" xml:"item-buy-684"`
	ContentQuotaItemBuy685             ContentQuotaItemBuy685 `bns:"item-buy-685" json:"item-buy-685" xml:"item-buy-685"`
	ContentQuotaItemBuy686             ContentQuotaItemBuy686 `bns:"item-buy-686" json:"item-buy-686" xml:"item-buy-686"`
	ContentQuotaItemBuy687             ContentQuotaItemBuy687 `bns:"item-buy-687" json:"item-buy-687" xml:"item-buy-687"`
	ContentQuotaItemBuy688             ContentQuotaItemBuy688 `bns:"item-buy-688" json:"item-buy-688" xml:"item-buy-688"`
	ContentQuotaItemBuy689             ContentQuotaItemBuy689 `bns:"item-buy-689" json:"item-buy-689" xml:"item-buy-689"`
	ContentQuotaItemBuy690             ContentQuotaItemBuy690 `bns:"item-buy-690" json:"item-buy-690" xml:"item-buy-690"`
	ContentQuotaItemBuy691             ContentQuotaItemBuy691 `bns:"item-buy-691" json:"item-buy-691" xml:"item-buy-691"`
	ContentQuotaItemBuy692             ContentQuotaItemBuy692 `bns:"item-buy-692" json:"item-buy-692" xml:"item-buy-692"`
	ContentQuotaItemBuy693             ContentQuotaItemBuy693 `bns:"item-buy-693" json:"item-buy-693" xml:"item-buy-693"`
	ContentQuotaItemBuy694             ContentQuotaItemBuy694 `bns:"item-buy-694" json:"item-buy-694" xml:"item-buy-694"`
	ContentQuotaItemBuy695             ContentQuotaItemBuy695 `bns:"item-buy-695" json:"item-buy-695" xml:"item-buy-695"`
	ContentQuotaItemBuy696             ContentQuotaItemBuy696 `bns:"item-buy-696" json:"item-buy-696" xml:"item-buy-696"`
	ContentQuotaItemBuy697             ContentQuotaItemBuy697 `bns:"item-buy-697" json:"item-buy-697" xml:"item-buy-697"`
	ContentQuotaItemBuy698             ContentQuotaItemBuy698 `bns:"item-buy-698" json:"item-buy-698" xml:"item-buy-698"`
	ContentQuotaItemBuy699             ContentQuotaItemBuy699 `bns:"item-buy-699" json:"item-buy-699" xml:"item-buy-699"`
	ContentQuotaItemBuy700             ContentQuotaItemBuy700 `bns:"item-buy-700" json:"item-buy-700" xml:"item-buy-700"`
	ContentQuotaDailyContentsReset     ContentQuotaDailyContentsReset `bns:"daily-contents-reset" json:"daily-contents-reset" xml:"daily-contents-reset"`
	ContentQuotaWeeklyContentsReset    ContentQuotaWeeklyContentsReset `bns:"weekly-contents-reset" json:"weekly-contents-reset" xml:"weekly-contents-reset"`
	ContentQuotaSpecificTarget         ContentQuotaSpecificTarget `bns:"specific-target" json:"specific-target" xml:"specific-target"`
	ContentQuotaTradeRestrict          ContentQuotaTradeRestrict `bns:"trade-restrict" json:"trade-restrict" xml:"trade-restrict"`
	ContentQuotaMarketTargetedSale     ContentQuotaMarketTargetedSale `bns:"market-targeted-sale" json:"market-targeted-sale" xml:"market-targeted-sale"`
	ContentQuotaFatigability           ContentQuotaFatigability `bns:"fatigability" json:"fatigability" xml:"fatigability"`
	ContentQuotaFatigabilityPccafe     ContentQuotaFatigabilityPccafe `bns:"fatigability-pccafe" json:"fatigability-pccafe" xml:"fatigability-pccafe"`
}

// 指定表名
func (ContentQuota) TableName() string {
	return "ContentQuotaData.xml"
}

// 指定版本
func (ContentQuota) TableVersion() string {
	return "11.0"
}


// ContentQuotaPublisher 枚举类型定义
type ContentQuotaPublisher string

const (
	ContentQuotaPublisher_NONE ContentQuotaPublisher = "NONE"
	ContentQuotaPublisher_NCK ContentQuotaPublisher = "NCK"
	ContentQuotaPublisher_NCA ContentQuotaPublisher = "NCA"
	ContentQuotaPublisher_NCJ ContentQuotaPublisher = "NCJ"
	ContentQuotaPublisher_NCT ContentQuotaPublisher = "NCT"
	ContentQuotaPublisher_INV ContentQuotaPublisher = "INV"
	ContentQuotaPublisher_TX ContentQuotaPublisher = "TX"
	ContentQuotaPublisher_NCK_NEO_GOLD ContentQuotaPublisher = "NCK_NEO_GOLD"
)

func (t *ContentQuotaPublisher) UnmarshalText(text []byte) error {
	*t = ContentQuotaPublisher(string(text))
	return nil
}


// ContentQuotaTargetType 枚举类型定义
type ContentQuotaTargetType string

const (
	ContentQuotaTargetType_CHARACTER ContentQuotaTargetType = "character"
	ContentQuotaTargetType_ACCOUNT ContentQuotaTargetType = "account"
)

func (t *ContentQuotaTargetType) UnmarshalText(text []byte) error {
	*t = ContentQuotaTargetType(string(text))
	return nil
}


// ContentQuotaChargeInterval 枚举类型定义
type ContentQuotaChargeInterval string

const (
	ContentQuotaChargeInterval_NONE ContentQuotaChargeInterval = "none"
	ContentQuotaChargeInterval_HOURLY ContentQuotaChargeInterval = "hourly"
	ContentQuotaChargeInterval_DAILY ContentQuotaChargeInterval = "daily"
	ContentQuotaChargeInterval_WEEKLY ContentQuotaChargeInterval = "weekly"
)

func (t *ContentQuotaChargeInterval) UnmarshalText(text []byte) error {
	*t = ContentQuotaChargeInterval(string(text))
	return nil
}


// ContentQuotaChargeDayOfWeek 枚举类型定义
type ContentQuotaChargeDayOfWeek string

const (
	ContentQuotaChargeDayOfWeek_SUN ContentQuotaChargeDayOfWeek = "sun"
	ContentQuotaChargeDayOfWeek_MON ContentQuotaChargeDayOfWeek = "mon"
	ContentQuotaChargeDayOfWeek_TUE ContentQuotaChargeDayOfWeek = "tue"
	ContentQuotaChargeDayOfWeek_WED ContentQuotaChargeDayOfWeek = "wed"
	ContentQuotaChargeDayOfWeek_THU ContentQuotaChargeDayOfWeek = "thu"
	ContentQuotaChargeDayOfWeek_FRI ContentQuotaChargeDayOfWeek = "fri"
	ContentQuotaChargeDayOfWeek_SAT ContentQuotaChargeDayOfWeek = "sat"
)

func (t *ContentQuotaChargeDayOfWeek) UnmarshalText(text []byte) error {
	*t = ContentQuotaChargeDayOfWeek(string(text))
	return nil
}


// ContentQuotaVitality 子结构
type ContentQuotaVitality struct {
	Following      string `bns:"following;max:0" json:"following" xml:"following,attr"`
	Delayed        string `bns:"delayed;max:0" json:"delayed" xml:"delayed,attr"`
	ExpBoostRatio  int32 `bns:"exp-boost-ratio;min:-2147483647;default:100" json:"exp-boost-ratio" xml:"exp-boost-ratio,attr"`
}

// ContentQuotaShopSale 子结构
type ContentQuotaShopSale struct {
}

// ContentQuotaGuildBattleField 子结构
type ContentQuotaGuildBattleField struct {
}

// ContentQuotaPublicRaid 子结构
type ContentQuotaPublicRaid struct {
}

// ContentQuotaMentorQuest 子结构
type ContentQuotaMentorQuest struct {
}

// ContentQuotaMenteeQuest 子结构
type ContentQuotaMenteeQuest struct {
}

// ContentQuotaLifeContents 子结构
type ContentQuotaLifeContents struct {
}

// ContentQuotaQuestRewardHongmoon 子结构
type ContentQuotaQuestRewardHongmoon struct {
}

// ContentQuotaQuestRewardMembership 子结构
type ContentQuotaQuestRewardMembership struct {
}

// ContentQuotaQuestRewardPccafe 子结构
type ContentQuotaQuestRewardPccafe struct {
}

// ContentQuotaItemBuy1 子结构
type ContentQuotaItemBuy1 struct {
}

// ContentQuotaItemBuy2 子结构
type ContentQuotaItemBuy2 struct {
}

// ContentQuotaItemBuy3 子结构
type ContentQuotaItemBuy3 struct {
}

// ContentQuotaItemBuy4 子结构
type ContentQuotaItemBuy4 struct {
}

// ContentQuotaItemBuy5 子结构
type ContentQuotaItemBuy5 struct {
}

// ContentQuotaItemBuy6 子结构
type ContentQuotaItemBuy6 struct {
}

// ContentQuotaItemBuy7 子结构
type ContentQuotaItemBuy7 struct {
}

// ContentQuotaItemBuy8 子结构
type ContentQuotaItemBuy8 struct {
}

// ContentQuotaItemBuy9 子结构
type ContentQuotaItemBuy9 struct {
}

// ContentQuotaItemBuy10 子结构
type ContentQuotaItemBuy10 struct {
}

// ContentQuotaItemBuy11 子结构
type ContentQuotaItemBuy11 struct {
}

// ContentQuotaItemBuy12 子结构
type ContentQuotaItemBuy12 struct {
}

// ContentQuotaItemBuy13 子结构
type ContentQuotaItemBuy13 struct {
}

// ContentQuotaItemBuy14 子结构
type ContentQuotaItemBuy14 struct {
}

// ContentQuotaItemBuy15 子结构
type ContentQuotaItemBuy15 struct {
}

// ContentQuotaItemBuy16 子结构
type ContentQuotaItemBuy16 struct {
}

// ContentQuotaItemBuy17 子结构
type ContentQuotaItemBuy17 struct {
}

// ContentQuotaItemBuy18 子结构
type ContentQuotaItemBuy18 struct {
}

// ContentQuotaItemBuy19 子结构
type ContentQuotaItemBuy19 struct {
}

// ContentQuotaItemBuy20 子结构
type ContentQuotaItemBuy20 struct {
}

// ContentQuotaItemBuy21 子结构
type ContentQuotaItemBuy21 struct {
}

// ContentQuotaItemBuy22 子结构
type ContentQuotaItemBuy22 struct {
}

// ContentQuotaItemBuy23 子结构
type ContentQuotaItemBuy23 struct {
}

// ContentQuotaItemBuy24 子结构
type ContentQuotaItemBuy24 struct {
}

// ContentQuotaItemBuy25 子结构
type ContentQuotaItemBuy25 struct {
}

// ContentQuotaItemBuy26 子结构
type ContentQuotaItemBuy26 struct {
}

// ContentQuotaItemBuy27 子结构
type ContentQuotaItemBuy27 struct {
}

// ContentQuotaItemBuy28 子结构
type ContentQuotaItemBuy28 struct {
}

// ContentQuotaItemBuy29 子结构
type ContentQuotaItemBuy29 struct {
}

// ContentQuotaItemBuy30 子结构
type ContentQuotaItemBuy30 struct {
}

// ContentQuotaItemBuy31 子结构
type ContentQuotaItemBuy31 struct {
}

// ContentQuotaItemBuy32 子结构
type ContentQuotaItemBuy32 struct {
}

// ContentQuotaItemBuy33 子结构
type ContentQuotaItemBuy33 struct {
}

// ContentQuotaItemBuy34 子结构
type ContentQuotaItemBuy34 struct {
}

// ContentQuotaItemBuy35 子结构
type ContentQuotaItemBuy35 struct {
}

// ContentQuotaItemBuy36 子结构
type ContentQuotaItemBuy36 struct {
}

// ContentQuotaItemBuy37 子结构
type ContentQuotaItemBuy37 struct {
}

// ContentQuotaItemBuy38 子结构
type ContentQuotaItemBuy38 struct {
}

// ContentQuotaItemBuy39 子结构
type ContentQuotaItemBuy39 struct {
}

// ContentQuotaItemBuy40 子结构
type ContentQuotaItemBuy40 struct {
}

// ContentQuotaItemBuy41 子结构
type ContentQuotaItemBuy41 struct {
}

// ContentQuotaItemBuy42 子结构
type ContentQuotaItemBuy42 struct {
}

// ContentQuotaItemBuy43 子结构
type ContentQuotaItemBuy43 struct {
}

// ContentQuotaItemBuy44 子结构
type ContentQuotaItemBuy44 struct {
}

// ContentQuotaItemBuy45 子结构
type ContentQuotaItemBuy45 struct {
}

// ContentQuotaItemBuy46 子结构
type ContentQuotaItemBuy46 struct {
}

// ContentQuotaItemBuy47 子结构
type ContentQuotaItemBuy47 struct {
}

// ContentQuotaItemBuy48 子结构
type ContentQuotaItemBuy48 struct {
}

// ContentQuotaItemBuy49 子结构
type ContentQuotaItemBuy49 struct {
}

// ContentQuotaItemBuy50 子结构
type ContentQuotaItemBuy50 struct {
}

// ContentQuotaItemBuy51 子结构
type ContentQuotaItemBuy51 struct {
}

// ContentQuotaItemBuy52 子结构
type ContentQuotaItemBuy52 struct {
}

// ContentQuotaItemBuy53 子结构
type ContentQuotaItemBuy53 struct {
}

// ContentQuotaItemBuy54 子结构
type ContentQuotaItemBuy54 struct {
}

// ContentQuotaItemBuy55 子结构
type ContentQuotaItemBuy55 struct {
}

// ContentQuotaItemBuy56 子结构
type ContentQuotaItemBuy56 struct {
}

// ContentQuotaItemBuy57 子结构
type ContentQuotaItemBuy57 struct {
}

// ContentQuotaItemBuy58 子结构
type ContentQuotaItemBuy58 struct {
}

// ContentQuotaItemBuy59 子结构
type ContentQuotaItemBuy59 struct {
}

// ContentQuotaItemBuy60 子结构
type ContentQuotaItemBuy60 struct {
}

// ContentQuotaItemBuy61 子结构
type ContentQuotaItemBuy61 struct {
}

// ContentQuotaItemBuy62 子结构
type ContentQuotaItemBuy62 struct {
}

// ContentQuotaItemBuy63 子结构
type ContentQuotaItemBuy63 struct {
}

// ContentQuotaItemBuy64 子结构
type ContentQuotaItemBuy64 struct {
}

// ContentQuotaItemBuy65 子结构
type ContentQuotaItemBuy65 struct {
}

// ContentQuotaItemBuy66 子结构
type ContentQuotaItemBuy66 struct {
}

// ContentQuotaItemBuy67 子结构
type ContentQuotaItemBuy67 struct {
}

// ContentQuotaItemBuy68 子结构
type ContentQuotaItemBuy68 struct {
}

// ContentQuotaItemBuy69 子结构
type ContentQuotaItemBuy69 struct {
}

// ContentQuotaItemBuy70 子结构
type ContentQuotaItemBuy70 struct {
}

// ContentQuotaItemBuy71 子结构
type ContentQuotaItemBuy71 struct {
}

// ContentQuotaItemBuy72 子结构
type ContentQuotaItemBuy72 struct {
}

// ContentQuotaItemBuy73 子结构
type ContentQuotaItemBuy73 struct {
}

// ContentQuotaItemBuy74 子结构
type ContentQuotaItemBuy74 struct {
}

// ContentQuotaItemBuy75 子结构
type ContentQuotaItemBuy75 struct {
}

// ContentQuotaItemBuy76 子结构
type ContentQuotaItemBuy76 struct {
}

// ContentQuotaItemBuy77 子结构
type ContentQuotaItemBuy77 struct {
}

// ContentQuotaItemBuy78 子结构
type ContentQuotaItemBuy78 struct {
}

// ContentQuotaItemBuy79 子结构
type ContentQuotaItemBuy79 struct {
}

// ContentQuotaItemBuy80 子结构
type ContentQuotaItemBuy80 struct {
}

// ContentQuotaItemBuy81 子结构
type ContentQuotaItemBuy81 struct {
}

// ContentQuotaItemBuy82 子结构
type ContentQuotaItemBuy82 struct {
}

// ContentQuotaItemBuy83 子结构
type ContentQuotaItemBuy83 struct {
}

// ContentQuotaItemBuy84 子结构
type ContentQuotaItemBuy84 struct {
}

// ContentQuotaItemBuy85 子结构
type ContentQuotaItemBuy85 struct {
}

// ContentQuotaItemBuy86 子结构
type ContentQuotaItemBuy86 struct {
}

// ContentQuotaItemBuy87 子结构
type ContentQuotaItemBuy87 struct {
}

// ContentQuotaItemBuy88 子结构
type ContentQuotaItemBuy88 struct {
}

// ContentQuotaItemBuy89 子结构
type ContentQuotaItemBuy89 struct {
}

// ContentQuotaItemBuy90 子结构
type ContentQuotaItemBuy90 struct {
}

// ContentQuotaItemBuy91 子结构
type ContentQuotaItemBuy91 struct {
}

// ContentQuotaItemBuy92 子结构
type ContentQuotaItemBuy92 struct {
}

// ContentQuotaItemBuy93 子结构
type ContentQuotaItemBuy93 struct {
}

// ContentQuotaItemBuy94 子结构
type ContentQuotaItemBuy94 struct {
}

// ContentQuotaItemBuy95 子结构
type ContentQuotaItemBuy95 struct {
}

// ContentQuotaItemBuy96 子结构
type ContentQuotaItemBuy96 struct {
}

// ContentQuotaItemBuy97 子结构
type ContentQuotaItemBuy97 struct {
}

// ContentQuotaItemBuy98 子结构
type ContentQuotaItemBuy98 struct {
}

// ContentQuotaItemBuy99 子结构
type ContentQuotaItemBuy99 struct {
}

// ContentQuotaItemBuy100 子结构
type ContentQuotaItemBuy100 struct {
}

// ContentQuotaItemBuy101 子结构
type ContentQuotaItemBuy101 struct {
}

// ContentQuotaItemBuy102 子结构
type ContentQuotaItemBuy102 struct {
}

// ContentQuotaItemBuy103 子结构
type ContentQuotaItemBuy103 struct {
}

// ContentQuotaItemBuy104 子结构
type ContentQuotaItemBuy104 struct {
}

// ContentQuotaItemBuy105 子结构
type ContentQuotaItemBuy105 struct {
}

// ContentQuotaItemBuy106 子结构
type ContentQuotaItemBuy106 struct {
}

// ContentQuotaItemBuy107 子结构
type ContentQuotaItemBuy107 struct {
}

// ContentQuotaItemBuy108 子结构
type ContentQuotaItemBuy108 struct {
}

// ContentQuotaItemBuy109 子结构
type ContentQuotaItemBuy109 struct {
}

// ContentQuotaItemBuy110 子结构
type ContentQuotaItemBuy110 struct {
}

// ContentQuotaItemBuy111 子结构
type ContentQuotaItemBuy111 struct {
}

// ContentQuotaItemBuy112 子结构
type ContentQuotaItemBuy112 struct {
}

// ContentQuotaItemBuy113 子结构
type ContentQuotaItemBuy113 struct {
}

// ContentQuotaItemBuy114 子结构
type ContentQuotaItemBuy114 struct {
}

// ContentQuotaItemBuy115 子结构
type ContentQuotaItemBuy115 struct {
}

// ContentQuotaItemBuy116 子结构
type ContentQuotaItemBuy116 struct {
}

// ContentQuotaItemBuy117 子结构
type ContentQuotaItemBuy117 struct {
}

// ContentQuotaItemBuy118 子结构
type ContentQuotaItemBuy118 struct {
}

// ContentQuotaItemBuy119 子结构
type ContentQuotaItemBuy119 struct {
}

// ContentQuotaItemBuy120 子结构
type ContentQuotaItemBuy120 struct {
}

// ContentQuotaItemBuy121 子结构
type ContentQuotaItemBuy121 struct {
}

// ContentQuotaItemBuy122 子结构
type ContentQuotaItemBuy122 struct {
}

// ContentQuotaItemBuy123 子结构
type ContentQuotaItemBuy123 struct {
}

// ContentQuotaItemBuy124 子结构
type ContentQuotaItemBuy124 struct {
}

// ContentQuotaItemBuy125 子结构
type ContentQuotaItemBuy125 struct {
}

// ContentQuotaItemBuy126 子结构
type ContentQuotaItemBuy126 struct {
}

// ContentQuotaItemBuy127 子结构
type ContentQuotaItemBuy127 struct {
}

// ContentQuotaItemBuy128 子结构
type ContentQuotaItemBuy128 struct {
}

// ContentQuotaItemBuy129 子结构
type ContentQuotaItemBuy129 struct {
}

// ContentQuotaItemBuy130 子结构
type ContentQuotaItemBuy130 struct {
}

// ContentQuotaItemBuy131 子结构
type ContentQuotaItemBuy131 struct {
}

// ContentQuotaItemBuy132 子结构
type ContentQuotaItemBuy132 struct {
}

// ContentQuotaItemBuy133 子结构
type ContentQuotaItemBuy133 struct {
}

// ContentQuotaItemBuy134 子结构
type ContentQuotaItemBuy134 struct {
}

// ContentQuotaItemBuy135 子结构
type ContentQuotaItemBuy135 struct {
}

// ContentQuotaItemBuy136 子结构
type ContentQuotaItemBuy136 struct {
}

// ContentQuotaItemBuy137 子结构
type ContentQuotaItemBuy137 struct {
}

// ContentQuotaItemBuy138 子结构
type ContentQuotaItemBuy138 struct {
}

// ContentQuotaItemBuy139 子结构
type ContentQuotaItemBuy139 struct {
}

// ContentQuotaItemBuy140 子结构
type ContentQuotaItemBuy140 struct {
}

// ContentQuotaItemBuy141 子结构
type ContentQuotaItemBuy141 struct {
}

// ContentQuotaItemBuy142 子结构
type ContentQuotaItemBuy142 struct {
}

// ContentQuotaItemBuy143 子结构
type ContentQuotaItemBuy143 struct {
}

// ContentQuotaItemBuy144 子结构
type ContentQuotaItemBuy144 struct {
}

// ContentQuotaItemBuy145 子结构
type ContentQuotaItemBuy145 struct {
}

// ContentQuotaItemBuy146 子结构
type ContentQuotaItemBuy146 struct {
}

// ContentQuotaItemBuy147 子结构
type ContentQuotaItemBuy147 struct {
}

// ContentQuotaItemBuy148 子结构
type ContentQuotaItemBuy148 struct {
}

// ContentQuotaItemBuy149 子结构
type ContentQuotaItemBuy149 struct {
}

// ContentQuotaItemBuy150 子结构
type ContentQuotaItemBuy150 struct {
}

// ContentQuotaItemBuy151 子结构
type ContentQuotaItemBuy151 struct {
}

// ContentQuotaItemBuy152 子结构
type ContentQuotaItemBuy152 struct {
}

// ContentQuotaItemBuy153 子结构
type ContentQuotaItemBuy153 struct {
}

// ContentQuotaItemBuy154 子结构
type ContentQuotaItemBuy154 struct {
}

// ContentQuotaItemBuy155 子结构
type ContentQuotaItemBuy155 struct {
}

// ContentQuotaItemBuy156 子结构
type ContentQuotaItemBuy156 struct {
}

// ContentQuotaItemBuy157 子结构
type ContentQuotaItemBuy157 struct {
}

// ContentQuotaItemBuy158 子结构
type ContentQuotaItemBuy158 struct {
}

// ContentQuotaItemBuy159 子结构
type ContentQuotaItemBuy159 struct {
}

// ContentQuotaItemBuy160 子结构
type ContentQuotaItemBuy160 struct {
}

// ContentQuotaItemBuy161 子结构
type ContentQuotaItemBuy161 struct {
}

// ContentQuotaItemBuy162 子结构
type ContentQuotaItemBuy162 struct {
}

// ContentQuotaItemBuy163 子结构
type ContentQuotaItemBuy163 struct {
}

// ContentQuotaItemBuy164 子结构
type ContentQuotaItemBuy164 struct {
}

// ContentQuotaItemBuy165 子结构
type ContentQuotaItemBuy165 struct {
}

// ContentQuotaItemBuy166 子结构
type ContentQuotaItemBuy166 struct {
}

// ContentQuotaItemBuy167 子结构
type ContentQuotaItemBuy167 struct {
}

// ContentQuotaItemBuy168 子结构
type ContentQuotaItemBuy168 struct {
}

// ContentQuotaItemBuy169 子结构
type ContentQuotaItemBuy169 struct {
}

// ContentQuotaItemBuy170 子结构
type ContentQuotaItemBuy170 struct {
}

// ContentQuotaItemBuy171 子结构
type ContentQuotaItemBuy171 struct {
}

// ContentQuotaItemBuy172 子结构
type ContentQuotaItemBuy172 struct {
}

// ContentQuotaItemBuy173 子结构
type ContentQuotaItemBuy173 struct {
}

// ContentQuotaItemBuy174 子结构
type ContentQuotaItemBuy174 struct {
}

// ContentQuotaItemBuy175 子结构
type ContentQuotaItemBuy175 struct {
}

// ContentQuotaItemBuy176 子结构
type ContentQuotaItemBuy176 struct {
}

// ContentQuotaItemBuy177 子结构
type ContentQuotaItemBuy177 struct {
}

// ContentQuotaItemBuy178 子结构
type ContentQuotaItemBuy178 struct {
}

// ContentQuotaItemBuy179 子结构
type ContentQuotaItemBuy179 struct {
}

// ContentQuotaItemBuy180 子结构
type ContentQuotaItemBuy180 struct {
}

// ContentQuotaItemBuy181 子结构
type ContentQuotaItemBuy181 struct {
}

// ContentQuotaItemBuy182 子结构
type ContentQuotaItemBuy182 struct {
}

// ContentQuotaItemBuy183 子结构
type ContentQuotaItemBuy183 struct {
}

// ContentQuotaItemBuy184 子结构
type ContentQuotaItemBuy184 struct {
}

// ContentQuotaItemBuy185 子结构
type ContentQuotaItemBuy185 struct {
}

// ContentQuotaItemBuy186 子结构
type ContentQuotaItemBuy186 struct {
}

// ContentQuotaItemBuy187 子结构
type ContentQuotaItemBuy187 struct {
}

// ContentQuotaItemBuy188 子结构
type ContentQuotaItemBuy188 struct {
}

// ContentQuotaItemBuy189 子结构
type ContentQuotaItemBuy189 struct {
}

// ContentQuotaItemBuy190 子结构
type ContentQuotaItemBuy190 struct {
}

// ContentQuotaItemBuy191 子结构
type ContentQuotaItemBuy191 struct {
}

// ContentQuotaItemBuy192 子结构
type ContentQuotaItemBuy192 struct {
}

// ContentQuotaItemBuy193 子结构
type ContentQuotaItemBuy193 struct {
}

// ContentQuotaItemBuy194 子结构
type ContentQuotaItemBuy194 struct {
}

// ContentQuotaItemBuy195 子结构
type ContentQuotaItemBuy195 struct {
}

// ContentQuotaItemBuy196 子结构
type ContentQuotaItemBuy196 struct {
}

// ContentQuotaItemBuy197 子结构
type ContentQuotaItemBuy197 struct {
}

// ContentQuotaItemBuy198 子结构
type ContentQuotaItemBuy198 struct {
}

// ContentQuotaItemBuy199 子结构
type ContentQuotaItemBuy199 struct {
}

// ContentQuotaItemBuy200 子结构
type ContentQuotaItemBuy200 struct {
}

// ContentQuotaItemBuy201 子结构
type ContentQuotaItemBuy201 struct {
}

// ContentQuotaItemBuy202 子结构
type ContentQuotaItemBuy202 struct {
}

// ContentQuotaItemBuy203 子结构
type ContentQuotaItemBuy203 struct {
}

// ContentQuotaItemBuy204 子结构
type ContentQuotaItemBuy204 struct {
}

// ContentQuotaItemBuy205 子结构
type ContentQuotaItemBuy205 struct {
}

// ContentQuotaItemBuy206 子结构
type ContentQuotaItemBuy206 struct {
}

// ContentQuotaItemBuy207 子结构
type ContentQuotaItemBuy207 struct {
}

// ContentQuotaItemBuy208 子结构
type ContentQuotaItemBuy208 struct {
}

// ContentQuotaItemBuy209 子结构
type ContentQuotaItemBuy209 struct {
}

// ContentQuotaItemBuy210 子结构
type ContentQuotaItemBuy210 struct {
}

// ContentQuotaItemBuy211 子结构
type ContentQuotaItemBuy211 struct {
}

// ContentQuotaItemBuy212 子结构
type ContentQuotaItemBuy212 struct {
}

// ContentQuotaItemBuy213 子结构
type ContentQuotaItemBuy213 struct {
}

// ContentQuotaItemBuy214 子结构
type ContentQuotaItemBuy214 struct {
}

// ContentQuotaItemBuy215 子结构
type ContentQuotaItemBuy215 struct {
}

// ContentQuotaItemBuy216 子结构
type ContentQuotaItemBuy216 struct {
}

// ContentQuotaItemBuy217 子结构
type ContentQuotaItemBuy217 struct {
}

// ContentQuotaItemBuy218 子结构
type ContentQuotaItemBuy218 struct {
}

// ContentQuotaItemBuy219 子结构
type ContentQuotaItemBuy219 struct {
}

// ContentQuotaItemBuy220 子结构
type ContentQuotaItemBuy220 struct {
}

// ContentQuotaItemBuy221 子结构
type ContentQuotaItemBuy221 struct {
}

// ContentQuotaItemBuy222 子结构
type ContentQuotaItemBuy222 struct {
}

// ContentQuotaItemBuy223 子结构
type ContentQuotaItemBuy223 struct {
}

// ContentQuotaItemBuy224 子结构
type ContentQuotaItemBuy224 struct {
}

// ContentQuotaItemBuy225 子结构
type ContentQuotaItemBuy225 struct {
}

// ContentQuotaItemBuy226 子结构
type ContentQuotaItemBuy226 struct {
}

// ContentQuotaItemBuy227 子结构
type ContentQuotaItemBuy227 struct {
}

// ContentQuotaItemBuy228 子结构
type ContentQuotaItemBuy228 struct {
}

// ContentQuotaItemBuy229 子结构
type ContentQuotaItemBuy229 struct {
}

// ContentQuotaItemBuy230 子结构
type ContentQuotaItemBuy230 struct {
}

// ContentQuotaItemBuy231 子结构
type ContentQuotaItemBuy231 struct {
}

// ContentQuotaItemBuy232 子结构
type ContentQuotaItemBuy232 struct {
}

// ContentQuotaItemBuy233 子结构
type ContentQuotaItemBuy233 struct {
}

// ContentQuotaItemBuy234 子结构
type ContentQuotaItemBuy234 struct {
}

// ContentQuotaItemBuy235 子结构
type ContentQuotaItemBuy235 struct {
}

// ContentQuotaItemBuy236 子结构
type ContentQuotaItemBuy236 struct {
}

// ContentQuotaItemBuy237 子结构
type ContentQuotaItemBuy237 struct {
}

// ContentQuotaItemBuy238 子结构
type ContentQuotaItemBuy238 struct {
}

// ContentQuotaItemBuy239 子结构
type ContentQuotaItemBuy239 struct {
}

// ContentQuotaItemBuy240 子结构
type ContentQuotaItemBuy240 struct {
}

// ContentQuotaItemBuy241 子结构
type ContentQuotaItemBuy241 struct {
}

// ContentQuotaItemBuy242 子结构
type ContentQuotaItemBuy242 struct {
}

// ContentQuotaItemBuy243 子结构
type ContentQuotaItemBuy243 struct {
}

// ContentQuotaItemBuy244 子结构
type ContentQuotaItemBuy244 struct {
}

// ContentQuotaItemBuy245 子结构
type ContentQuotaItemBuy245 struct {
}

// ContentQuotaItemBuy246 子结构
type ContentQuotaItemBuy246 struct {
}

// ContentQuotaItemBuy247 子结构
type ContentQuotaItemBuy247 struct {
}

// ContentQuotaItemBuy248 子结构
type ContentQuotaItemBuy248 struct {
}

// ContentQuotaItemBuy249 子结构
type ContentQuotaItemBuy249 struct {
}

// ContentQuotaItemBuy250 子结构
type ContentQuotaItemBuy250 struct {
}

// ContentQuotaItemBuy251 子结构
type ContentQuotaItemBuy251 struct {
}

// ContentQuotaItemBuy252 子结构
type ContentQuotaItemBuy252 struct {
}

// ContentQuotaItemBuy253 子结构
type ContentQuotaItemBuy253 struct {
}

// ContentQuotaItemBuy254 子结构
type ContentQuotaItemBuy254 struct {
}

// ContentQuotaItemBuy255 子结构
type ContentQuotaItemBuy255 struct {
}

// ContentQuotaItemBuy256 子结构
type ContentQuotaItemBuy256 struct {
}

// ContentQuotaItemBuy257 子结构
type ContentQuotaItemBuy257 struct {
}

// ContentQuotaItemBuy258 子结构
type ContentQuotaItemBuy258 struct {
}

// ContentQuotaItemBuy259 子结构
type ContentQuotaItemBuy259 struct {
}

// ContentQuotaItemBuy260 子结构
type ContentQuotaItemBuy260 struct {
}

// ContentQuotaItemBuy261 子结构
type ContentQuotaItemBuy261 struct {
}

// ContentQuotaItemBuy262 子结构
type ContentQuotaItemBuy262 struct {
}

// ContentQuotaItemBuy263 子结构
type ContentQuotaItemBuy263 struct {
}

// ContentQuotaItemBuy264 子结构
type ContentQuotaItemBuy264 struct {
}

// ContentQuotaItemBuy265 子结构
type ContentQuotaItemBuy265 struct {
}

// ContentQuotaItemBuy266 子结构
type ContentQuotaItemBuy266 struct {
}

// ContentQuotaItemBuy267 子结构
type ContentQuotaItemBuy267 struct {
}

// ContentQuotaItemBuy268 子结构
type ContentQuotaItemBuy268 struct {
}

// ContentQuotaItemBuy269 子结构
type ContentQuotaItemBuy269 struct {
}

// ContentQuotaItemBuy270 子结构
type ContentQuotaItemBuy270 struct {
}

// ContentQuotaItemBuy271 子结构
type ContentQuotaItemBuy271 struct {
}

// ContentQuotaItemBuy272 子结构
type ContentQuotaItemBuy272 struct {
}

// ContentQuotaItemBuy273 子结构
type ContentQuotaItemBuy273 struct {
}

// ContentQuotaItemBuy274 子结构
type ContentQuotaItemBuy274 struct {
}

// ContentQuotaItemBuy275 子结构
type ContentQuotaItemBuy275 struct {
}

// ContentQuotaItemBuy276 子结构
type ContentQuotaItemBuy276 struct {
}

// ContentQuotaItemBuy277 子结构
type ContentQuotaItemBuy277 struct {
}

// ContentQuotaItemBuy278 子结构
type ContentQuotaItemBuy278 struct {
}

// ContentQuotaItemBuy279 子结构
type ContentQuotaItemBuy279 struct {
}

// ContentQuotaItemBuy280 子结构
type ContentQuotaItemBuy280 struct {
}

// ContentQuotaItemBuy281 子结构
type ContentQuotaItemBuy281 struct {
}

// ContentQuotaItemBuy282 子结构
type ContentQuotaItemBuy282 struct {
}

// ContentQuotaItemBuy283 子结构
type ContentQuotaItemBuy283 struct {
}

// ContentQuotaItemBuy284 子结构
type ContentQuotaItemBuy284 struct {
}

// ContentQuotaItemBuy285 子结构
type ContentQuotaItemBuy285 struct {
}

// ContentQuotaItemBuy286 子结构
type ContentQuotaItemBuy286 struct {
}

// ContentQuotaItemBuy287 子结构
type ContentQuotaItemBuy287 struct {
}

// ContentQuotaItemBuy288 子结构
type ContentQuotaItemBuy288 struct {
}

// ContentQuotaItemBuy289 子结构
type ContentQuotaItemBuy289 struct {
}

// ContentQuotaItemBuy290 子结构
type ContentQuotaItemBuy290 struct {
}

// ContentQuotaItemBuy291 子结构
type ContentQuotaItemBuy291 struct {
}

// ContentQuotaItemBuy292 子结构
type ContentQuotaItemBuy292 struct {
}

// ContentQuotaItemBuy293 子结构
type ContentQuotaItemBuy293 struct {
}

// ContentQuotaItemBuy294 子结构
type ContentQuotaItemBuy294 struct {
}

// ContentQuotaItemBuy295 子结构
type ContentQuotaItemBuy295 struct {
}

// ContentQuotaItemBuy296 子结构
type ContentQuotaItemBuy296 struct {
}

// ContentQuotaItemBuy297 子结构
type ContentQuotaItemBuy297 struct {
}

// ContentQuotaItemBuy298 子结构
type ContentQuotaItemBuy298 struct {
}

// ContentQuotaItemBuy299 子结构
type ContentQuotaItemBuy299 struct {
}

// ContentQuotaItemBuy300 子结构
type ContentQuotaItemBuy300 struct {
}

// ContentQuotaItemBuy301 子结构
type ContentQuotaItemBuy301 struct {
}

// ContentQuotaItemBuy302 子结构
type ContentQuotaItemBuy302 struct {
}

// ContentQuotaItemBuy303 子结构
type ContentQuotaItemBuy303 struct {
}

// ContentQuotaItemBuy304 子结构
type ContentQuotaItemBuy304 struct {
}

// ContentQuotaItemBuy305 子结构
type ContentQuotaItemBuy305 struct {
}

// ContentQuotaItemBuy306 子结构
type ContentQuotaItemBuy306 struct {
}

// ContentQuotaItemBuy307 子结构
type ContentQuotaItemBuy307 struct {
}

// ContentQuotaItemBuy308 子结构
type ContentQuotaItemBuy308 struct {
}

// ContentQuotaItemBuy309 子结构
type ContentQuotaItemBuy309 struct {
}

// ContentQuotaItemBuy310 子结构
type ContentQuotaItemBuy310 struct {
}

// ContentQuotaItemBuy311 子结构
type ContentQuotaItemBuy311 struct {
}

// ContentQuotaItemBuy312 子结构
type ContentQuotaItemBuy312 struct {
}

// ContentQuotaItemBuy313 子结构
type ContentQuotaItemBuy313 struct {
}

// ContentQuotaItemBuy314 子结构
type ContentQuotaItemBuy314 struct {
}

// ContentQuotaItemBuy315 子结构
type ContentQuotaItemBuy315 struct {
}

// ContentQuotaItemBuy316 子结构
type ContentQuotaItemBuy316 struct {
}

// ContentQuotaItemBuy317 子结构
type ContentQuotaItemBuy317 struct {
}

// ContentQuotaItemBuy318 子结构
type ContentQuotaItemBuy318 struct {
}

// ContentQuotaItemBuy319 子结构
type ContentQuotaItemBuy319 struct {
}

// ContentQuotaItemBuy320 子结构
type ContentQuotaItemBuy320 struct {
}

// ContentQuotaItemBuy321 子结构
type ContentQuotaItemBuy321 struct {
}

// ContentQuotaItemBuy322 子结构
type ContentQuotaItemBuy322 struct {
}

// ContentQuotaItemBuy323 子结构
type ContentQuotaItemBuy323 struct {
}

// ContentQuotaItemBuy324 子结构
type ContentQuotaItemBuy324 struct {
}

// ContentQuotaItemBuy325 子结构
type ContentQuotaItemBuy325 struct {
}

// ContentQuotaItemBuy326 子结构
type ContentQuotaItemBuy326 struct {
}

// ContentQuotaItemBuy327 子结构
type ContentQuotaItemBuy327 struct {
}

// ContentQuotaItemBuy328 子结构
type ContentQuotaItemBuy328 struct {
}

// ContentQuotaItemBuy329 子结构
type ContentQuotaItemBuy329 struct {
}

// ContentQuotaItemBuy330 子结构
type ContentQuotaItemBuy330 struct {
}

// ContentQuotaItemBuy331 子结构
type ContentQuotaItemBuy331 struct {
}

// ContentQuotaItemBuy332 子结构
type ContentQuotaItemBuy332 struct {
}

// ContentQuotaItemBuy333 子结构
type ContentQuotaItemBuy333 struct {
}

// ContentQuotaItemBuy334 子结构
type ContentQuotaItemBuy334 struct {
}

// ContentQuotaItemBuy335 子结构
type ContentQuotaItemBuy335 struct {
}

// ContentQuotaItemBuy336 子结构
type ContentQuotaItemBuy336 struct {
}

// ContentQuotaItemBuy337 子结构
type ContentQuotaItemBuy337 struct {
}

// ContentQuotaItemBuy338 子结构
type ContentQuotaItemBuy338 struct {
}

// ContentQuotaItemBuy339 子结构
type ContentQuotaItemBuy339 struct {
}

// ContentQuotaItemBuy340 子结构
type ContentQuotaItemBuy340 struct {
}

// ContentQuotaItemBuy341 子结构
type ContentQuotaItemBuy341 struct {
}

// ContentQuotaItemBuy342 子结构
type ContentQuotaItemBuy342 struct {
}

// ContentQuotaItemBuy343 子结构
type ContentQuotaItemBuy343 struct {
}

// ContentQuotaItemBuy344 子结构
type ContentQuotaItemBuy344 struct {
}

// ContentQuotaItemBuy345 子结构
type ContentQuotaItemBuy345 struct {
}

// ContentQuotaItemBuy346 子结构
type ContentQuotaItemBuy346 struct {
}

// ContentQuotaItemBuy347 子结构
type ContentQuotaItemBuy347 struct {
}

// ContentQuotaItemBuy348 子结构
type ContentQuotaItemBuy348 struct {
}

// ContentQuotaItemBuy349 子结构
type ContentQuotaItemBuy349 struct {
}

// ContentQuotaItemBuy350 子结构
type ContentQuotaItemBuy350 struct {
}

// ContentQuotaItemBuy351 子结构
type ContentQuotaItemBuy351 struct {
}

// ContentQuotaItemBuy352 子结构
type ContentQuotaItemBuy352 struct {
}

// ContentQuotaItemBuy353 子结构
type ContentQuotaItemBuy353 struct {
}

// ContentQuotaItemBuy354 子结构
type ContentQuotaItemBuy354 struct {
}

// ContentQuotaItemBuy355 子结构
type ContentQuotaItemBuy355 struct {
}

// ContentQuotaItemBuy356 子结构
type ContentQuotaItemBuy356 struct {
}

// ContentQuotaItemBuy357 子结构
type ContentQuotaItemBuy357 struct {
}

// ContentQuotaItemBuy358 子结构
type ContentQuotaItemBuy358 struct {
}

// ContentQuotaItemBuy359 子结构
type ContentQuotaItemBuy359 struct {
}

// ContentQuotaItemBuy360 子结构
type ContentQuotaItemBuy360 struct {
}

// ContentQuotaItemBuy361 子结构
type ContentQuotaItemBuy361 struct {
}

// ContentQuotaItemBuy362 子结构
type ContentQuotaItemBuy362 struct {
}

// ContentQuotaItemBuy363 子结构
type ContentQuotaItemBuy363 struct {
}

// ContentQuotaItemBuy364 子结构
type ContentQuotaItemBuy364 struct {
}

// ContentQuotaItemBuy365 子结构
type ContentQuotaItemBuy365 struct {
}

// ContentQuotaItemBuy366 子结构
type ContentQuotaItemBuy366 struct {
}

// ContentQuotaItemBuy367 子结构
type ContentQuotaItemBuy367 struct {
}

// ContentQuotaItemBuy368 子结构
type ContentQuotaItemBuy368 struct {
}

// ContentQuotaItemBuy369 子结构
type ContentQuotaItemBuy369 struct {
}

// ContentQuotaItemBuy370 子结构
type ContentQuotaItemBuy370 struct {
}

// ContentQuotaItemBuy371 子结构
type ContentQuotaItemBuy371 struct {
}

// ContentQuotaItemBuy372 子结构
type ContentQuotaItemBuy372 struct {
}

// ContentQuotaItemBuy373 子结构
type ContentQuotaItemBuy373 struct {
}

// ContentQuotaItemBuy374 子结构
type ContentQuotaItemBuy374 struct {
}

// ContentQuotaItemBuy375 子结构
type ContentQuotaItemBuy375 struct {
}

// ContentQuotaItemBuy376 子结构
type ContentQuotaItemBuy376 struct {
}

// ContentQuotaItemBuy377 子结构
type ContentQuotaItemBuy377 struct {
}

// ContentQuotaItemBuy378 子结构
type ContentQuotaItemBuy378 struct {
}

// ContentQuotaItemBuy379 子结构
type ContentQuotaItemBuy379 struct {
}

// ContentQuotaItemBuy380 子结构
type ContentQuotaItemBuy380 struct {
}

// ContentQuotaItemBuy381 子结构
type ContentQuotaItemBuy381 struct {
}

// ContentQuotaItemBuy382 子结构
type ContentQuotaItemBuy382 struct {
}

// ContentQuotaItemBuy383 子结构
type ContentQuotaItemBuy383 struct {
}

// ContentQuotaItemBuy384 子结构
type ContentQuotaItemBuy384 struct {
}

// ContentQuotaItemBuy385 子结构
type ContentQuotaItemBuy385 struct {
}

// ContentQuotaItemBuy386 子结构
type ContentQuotaItemBuy386 struct {
}

// ContentQuotaItemBuy387 子结构
type ContentQuotaItemBuy387 struct {
}

// ContentQuotaItemBuy388 子结构
type ContentQuotaItemBuy388 struct {
}

// ContentQuotaItemBuy389 子结构
type ContentQuotaItemBuy389 struct {
}

// ContentQuotaItemBuy390 子结构
type ContentQuotaItemBuy390 struct {
}

// ContentQuotaItemBuy391 子结构
type ContentQuotaItemBuy391 struct {
}

// ContentQuotaItemBuy392 子结构
type ContentQuotaItemBuy392 struct {
}

// ContentQuotaItemBuy393 子结构
type ContentQuotaItemBuy393 struct {
}

// ContentQuotaItemBuy394 子结构
type ContentQuotaItemBuy394 struct {
}

// ContentQuotaItemBuy395 子结构
type ContentQuotaItemBuy395 struct {
}

// ContentQuotaItemBuy396 子结构
type ContentQuotaItemBuy396 struct {
}

// ContentQuotaItemBuy397 子结构
type ContentQuotaItemBuy397 struct {
}

// ContentQuotaItemBuy398 子结构
type ContentQuotaItemBuy398 struct {
}

// ContentQuotaItemBuy399 子结构
type ContentQuotaItemBuy399 struct {
}

// ContentQuotaItemBuy400 子结构
type ContentQuotaItemBuy400 struct {
}

// ContentQuotaItemBuy401 子结构
type ContentQuotaItemBuy401 struct {
}

// ContentQuotaItemBuy402 子结构
type ContentQuotaItemBuy402 struct {
}

// ContentQuotaItemBuy403 子结构
type ContentQuotaItemBuy403 struct {
}

// ContentQuotaItemBuy404 子结构
type ContentQuotaItemBuy404 struct {
}

// ContentQuotaItemBuy405 子结构
type ContentQuotaItemBuy405 struct {
}

// ContentQuotaItemBuy406 子结构
type ContentQuotaItemBuy406 struct {
}

// ContentQuotaItemBuy407 子结构
type ContentQuotaItemBuy407 struct {
}

// ContentQuotaItemBuy408 子结构
type ContentQuotaItemBuy408 struct {
}

// ContentQuotaItemBuy409 子结构
type ContentQuotaItemBuy409 struct {
}

// ContentQuotaItemBuy410 子结构
type ContentQuotaItemBuy410 struct {
}

// ContentQuotaItemBuy411 子结构
type ContentQuotaItemBuy411 struct {
}

// ContentQuotaItemBuy412 子结构
type ContentQuotaItemBuy412 struct {
}

// ContentQuotaItemBuy413 子结构
type ContentQuotaItemBuy413 struct {
}

// ContentQuotaItemBuy414 子结构
type ContentQuotaItemBuy414 struct {
}

// ContentQuotaItemBuy415 子结构
type ContentQuotaItemBuy415 struct {
}

// ContentQuotaItemBuy416 子结构
type ContentQuotaItemBuy416 struct {
}

// ContentQuotaItemBuy417 子结构
type ContentQuotaItemBuy417 struct {
}

// ContentQuotaItemBuy418 子结构
type ContentQuotaItemBuy418 struct {
}

// ContentQuotaItemBuy419 子结构
type ContentQuotaItemBuy419 struct {
}

// ContentQuotaItemBuy420 子结构
type ContentQuotaItemBuy420 struct {
}

// ContentQuotaItemBuy421 子结构
type ContentQuotaItemBuy421 struct {
}

// ContentQuotaItemBuy422 子结构
type ContentQuotaItemBuy422 struct {
}

// ContentQuotaItemBuy423 子结构
type ContentQuotaItemBuy423 struct {
}

// ContentQuotaItemBuy424 子结构
type ContentQuotaItemBuy424 struct {
}

// ContentQuotaItemBuy425 子结构
type ContentQuotaItemBuy425 struct {
}

// ContentQuotaItemBuy426 子结构
type ContentQuotaItemBuy426 struct {
}

// ContentQuotaItemBuy427 子结构
type ContentQuotaItemBuy427 struct {
}

// ContentQuotaItemBuy428 子结构
type ContentQuotaItemBuy428 struct {
}

// ContentQuotaItemBuy429 子结构
type ContentQuotaItemBuy429 struct {
}

// ContentQuotaItemBuy430 子结构
type ContentQuotaItemBuy430 struct {
}

// ContentQuotaItemBuy431 子结构
type ContentQuotaItemBuy431 struct {
}

// ContentQuotaItemBuy432 子结构
type ContentQuotaItemBuy432 struct {
}

// ContentQuotaItemBuy433 子结构
type ContentQuotaItemBuy433 struct {
}

// ContentQuotaItemBuy434 子结构
type ContentQuotaItemBuy434 struct {
}

// ContentQuotaItemBuy435 子结构
type ContentQuotaItemBuy435 struct {
}

// ContentQuotaItemBuy436 子结构
type ContentQuotaItemBuy436 struct {
}

// ContentQuotaItemBuy437 子结构
type ContentQuotaItemBuy437 struct {
}

// ContentQuotaItemBuy438 子结构
type ContentQuotaItemBuy438 struct {
}

// ContentQuotaItemBuy439 子结构
type ContentQuotaItemBuy439 struct {
}

// ContentQuotaItemBuy440 子结构
type ContentQuotaItemBuy440 struct {
}

// ContentQuotaItemBuy441 子结构
type ContentQuotaItemBuy441 struct {
}

// ContentQuotaItemBuy442 子结构
type ContentQuotaItemBuy442 struct {
}

// ContentQuotaItemBuy443 子结构
type ContentQuotaItemBuy443 struct {
}

// ContentQuotaItemBuy444 子结构
type ContentQuotaItemBuy444 struct {
}

// ContentQuotaItemBuy445 子结构
type ContentQuotaItemBuy445 struct {
}

// ContentQuotaItemBuy446 子结构
type ContentQuotaItemBuy446 struct {
}

// ContentQuotaItemBuy447 子结构
type ContentQuotaItemBuy447 struct {
}

// ContentQuotaItemBuy448 子结构
type ContentQuotaItemBuy448 struct {
}

// ContentQuotaItemBuy449 子结构
type ContentQuotaItemBuy449 struct {
}

// ContentQuotaItemBuy450 子结构
type ContentQuotaItemBuy450 struct {
}

// ContentQuotaItemBuy451 子结构
type ContentQuotaItemBuy451 struct {
}

// ContentQuotaItemBuy452 子结构
type ContentQuotaItemBuy452 struct {
}

// ContentQuotaItemBuy453 子结构
type ContentQuotaItemBuy453 struct {
}

// ContentQuotaItemBuy454 子结构
type ContentQuotaItemBuy454 struct {
}

// ContentQuotaItemBuy455 子结构
type ContentQuotaItemBuy455 struct {
}

// ContentQuotaItemBuy456 子结构
type ContentQuotaItemBuy456 struct {
}

// ContentQuotaItemBuy457 子结构
type ContentQuotaItemBuy457 struct {
}

// ContentQuotaItemBuy458 子结构
type ContentQuotaItemBuy458 struct {
}

// ContentQuotaItemBuy459 子结构
type ContentQuotaItemBuy459 struct {
}

// ContentQuotaItemBuy460 子结构
type ContentQuotaItemBuy460 struct {
}

// ContentQuotaItemBuy461 子结构
type ContentQuotaItemBuy461 struct {
}

// ContentQuotaItemBuy462 子结构
type ContentQuotaItemBuy462 struct {
}

// ContentQuotaItemBuy463 子结构
type ContentQuotaItemBuy463 struct {
}

// ContentQuotaItemBuy464 子结构
type ContentQuotaItemBuy464 struct {
}

// ContentQuotaItemBuy465 子结构
type ContentQuotaItemBuy465 struct {
}

// ContentQuotaItemBuy466 子结构
type ContentQuotaItemBuy466 struct {
}

// ContentQuotaItemBuy467 子结构
type ContentQuotaItemBuy467 struct {
}

// ContentQuotaItemBuy468 子结构
type ContentQuotaItemBuy468 struct {
}

// ContentQuotaItemBuy469 子结构
type ContentQuotaItemBuy469 struct {
}

// ContentQuotaItemBuy470 子结构
type ContentQuotaItemBuy470 struct {
}

// ContentQuotaItemBuy471 子结构
type ContentQuotaItemBuy471 struct {
}

// ContentQuotaItemBuy472 子结构
type ContentQuotaItemBuy472 struct {
}

// ContentQuotaItemBuy473 子结构
type ContentQuotaItemBuy473 struct {
}

// ContentQuotaItemBuy474 子结构
type ContentQuotaItemBuy474 struct {
}

// ContentQuotaItemBuy475 子结构
type ContentQuotaItemBuy475 struct {
}

// ContentQuotaItemBuy476 子结构
type ContentQuotaItemBuy476 struct {
}

// ContentQuotaItemBuy477 子结构
type ContentQuotaItemBuy477 struct {
}

// ContentQuotaItemBuy478 子结构
type ContentQuotaItemBuy478 struct {
}

// ContentQuotaItemBuy479 子结构
type ContentQuotaItemBuy479 struct {
}

// ContentQuotaItemBuy480 子结构
type ContentQuotaItemBuy480 struct {
}

// ContentQuotaItemBuy481 子结构
type ContentQuotaItemBuy481 struct {
}

// ContentQuotaItemBuy482 子结构
type ContentQuotaItemBuy482 struct {
}

// ContentQuotaItemBuy483 子结构
type ContentQuotaItemBuy483 struct {
}

// ContentQuotaItemBuy484 子结构
type ContentQuotaItemBuy484 struct {
}

// ContentQuotaItemBuy485 子结构
type ContentQuotaItemBuy485 struct {
}

// ContentQuotaItemBuy486 子结构
type ContentQuotaItemBuy486 struct {
}

// ContentQuotaItemBuy487 子结构
type ContentQuotaItemBuy487 struct {
}

// ContentQuotaItemBuy488 子结构
type ContentQuotaItemBuy488 struct {
}

// ContentQuotaItemBuy489 子结构
type ContentQuotaItemBuy489 struct {
}

// ContentQuotaItemBuy490 子结构
type ContentQuotaItemBuy490 struct {
}

// ContentQuotaItemBuy491 子结构
type ContentQuotaItemBuy491 struct {
}

// ContentQuotaItemBuy492 子结构
type ContentQuotaItemBuy492 struct {
}

// ContentQuotaItemBuy493 子结构
type ContentQuotaItemBuy493 struct {
}

// ContentQuotaItemBuy494 子结构
type ContentQuotaItemBuy494 struct {
}

// ContentQuotaItemBuy495 子结构
type ContentQuotaItemBuy495 struct {
}

// ContentQuotaItemBuy496 子结构
type ContentQuotaItemBuy496 struct {
}

// ContentQuotaItemBuy497 子结构
type ContentQuotaItemBuy497 struct {
}

// ContentQuotaItemBuy498 子结构
type ContentQuotaItemBuy498 struct {
}

// ContentQuotaItemBuy499 子结构
type ContentQuotaItemBuy499 struct {
}

// ContentQuotaItemBuy500 子结构
type ContentQuotaItemBuy500 struct {
}

// ContentQuotaItemBuy501 子结构
type ContentQuotaItemBuy501 struct {
}

// ContentQuotaItemBuy502 子结构
type ContentQuotaItemBuy502 struct {
}

// ContentQuotaItemBuy503 子结构
type ContentQuotaItemBuy503 struct {
}

// ContentQuotaItemBuy504 子结构
type ContentQuotaItemBuy504 struct {
}

// ContentQuotaItemBuy505 子结构
type ContentQuotaItemBuy505 struct {
}

// ContentQuotaItemBuy506 子结构
type ContentQuotaItemBuy506 struct {
}

// ContentQuotaItemBuy507 子结构
type ContentQuotaItemBuy507 struct {
}

// ContentQuotaItemBuy508 子结构
type ContentQuotaItemBuy508 struct {
}

// ContentQuotaItemBuy509 子结构
type ContentQuotaItemBuy509 struct {
}

// ContentQuotaItemBuy510 子结构
type ContentQuotaItemBuy510 struct {
}

// ContentQuotaItemBuy511 子结构
type ContentQuotaItemBuy511 struct {
}

// ContentQuotaItemBuy512 子结构
type ContentQuotaItemBuy512 struct {
}

// ContentQuotaItemBuy513 子结构
type ContentQuotaItemBuy513 struct {
}

// ContentQuotaItemBuy514 子结构
type ContentQuotaItemBuy514 struct {
}

// ContentQuotaItemBuy515 子结构
type ContentQuotaItemBuy515 struct {
}

// ContentQuotaItemBuy516 子结构
type ContentQuotaItemBuy516 struct {
}

// ContentQuotaItemBuy517 子结构
type ContentQuotaItemBuy517 struct {
}

// ContentQuotaItemBuy518 子结构
type ContentQuotaItemBuy518 struct {
}

// ContentQuotaItemBuy519 子结构
type ContentQuotaItemBuy519 struct {
}

// ContentQuotaItemBuy520 子结构
type ContentQuotaItemBuy520 struct {
}

// ContentQuotaItemBuy521 子结构
type ContentQuotaItemBuy521 struct {
}

// ContentQuotaItemBuy522 子结构
type ContentQuotaItemBuy522 struct {
}

// ContentQuotaItemBuy523 子结构
type ContentQuotaItemBuy523 struct {
}

// ContentQuotaItemBuy524 子结构
type ContentQuotaItemBuy524 struct {
}

// ContentQuotaItemBuy525 子结构
type ContentQuotaItemBuy525 struct {
}

// ContentQuotaItemBuy526 子结构
type ContentQuotaItemBuy526 struct {
}

// ContentQuotaItemBuy527 子结构
type ContentQuotaItemBuy527 struct {
}

// ContentQuotaItemBuy528 子结构
type ContentQuotaItemBuy528 struct {
}

// ContentQuotaItemBuy529 子结构
type ContentQuotaItemBuy529 struct {
}

// ContentQuotaItemBuy530 子结构
type ContentQuotaItemBuy530 struct {
}

// ContentQuotaItemBuy531 子结构
type ContentQuotaItemBuy531 struct {
}

// ContentQuotaItemBuy532 子结构
type ContentQuotaItemBuy532 struct {
}

// ContentQuotaItemBuy533 子结构
type ContentQuotaItemBuy533 struct {
}

// ContentQuotaItemBuy534 子结构
type ContentQuotaItemBuy534 struct {
}

// ContentQuotaItemBuy535 子结构
type ContentQuotaItemBuy535 struct {
}

// ContentQuotaItemBuy536 子结构
type ContentQuotaItemBuy536 struct {
}

// ContentQuotaItemBuy537 子结构
type ContentQuotaItemBuy537 struct {
}

// ContentQuotaItemBuy538 子结构
type ContentQuotaItemBuy538 struct {
}

// ContentQuotaItemBuy539 子结构
type ContentQuotaItemBuy539 struct {
}

// ContentQuotaItemBuy540 子结构
type ContentQuotaItemBuy540 struct {
}

// ContentQuotaItemBuy541 子结构
type ContentQuotaItemBuy541 struct {
}

// ContentQuotaItemBuy542 子结构
type ContentQuotaItemBuy542 struct {
}

// ContentQuotaItemBuy543 子结构
type ContentQuotaItemBuy543 struct {
}

// ContentQuotaItemBuy544 子结构
type ContentQuotaItemBuy544 struct {
}

// ContentQuotaItemBuy545 子结构
type ContentQuotaItemBuy545 struct {
}

// ContentQuotaItemBuy546 子结构
type ContentQuotaItemBuy546 struct {
}

// ContentQuotaItemBuy547 子结构
type ContentQuotaItemBuy547 struct {
}

// ContentQuotaItemBuy548 子结构
type ContentQuotaItemBuy548 struct {
}

// ContentQuotaItemBuy549 子结构
type ContentQuotaItemBuy549 struct {
}

// ContentQuotaItemBuy550 子结构
type ContentQuotaItemBuy550 struct {
}

// ContentQuotaItemBuy551 子结构
type ContentQuotaItemBuy551 struct {
}

// ContentQuotaItemBuy552 子结构
type ContentQuotaItemBuy552 struct {
}

// ContentQuotaItemBuy553 子结构
type ContentQuotaItemBuy553 struct {
}

// ContentQuotaItemBuy554 子结构
type ContentQuotaItemBuy554 struct {
}

// ContentQuotaItemBuy555 子结构
type ContentQuotaItemBuy555 struct {
}

// ContentQuotaItemBuy556 子结构
type ContentQuotaItemBuy556 struct {
}

// ContentQuotaItemBuy557 子结构
type ContentQuotaItemBuy557 struct {
}

// ContentQuotaItemBuy558 子结构
type ContentQuotaItemBuy558 struct {
}

// ContentQuotaItemBuy559 子结构
type ContentQuotaItemBuy559 struct {
}

// ContentQuotaItemBuy560 子结构
type ContentQuotaItemBuy560 struct {
}

// ContentQuotaItemBuy561 子结构
type ContentQuotaItemBuy561 struct {
}

// ContentQuotaItemBuy562 子结构
type ContentQuotaItemBuy562 struct {
}

// ContentQuotaItemBuy563 子结构
type ContentQuotaItemBuy563 struct {
}

// ContentQuotaItemBuy564 子结构
type ContentQuotaItemBuy564 struct {
}

// ContentQuotaItemBuy565 子结构
type ContentQuotaItemBuy565 struct {
}

// ContentQuotaItemBuy566 子结构
type ContentQuotaItemBuy566 struct {
}

// ContentQuotaItemBuy567 子结构
type ContentQuotaItemBuy567 struct {
}

// ContentQuotaItemBuy568 子结构
type ContentQuotaItemBuy568 struct {
}

// ContentQuotaItemBuy569 子结构
type ContentQuotaItemBuy569 struct {
}

// ContentQuotaItemBuy570 子结构
type ContentQuotaItemBuy570 struct {
}

// ContentQuotaItemBuy571 子结构
type ContentQuotaItemBuy571 struct {
}

// ContentQuotaItemBuy572 子结构
type ContentQuotaItemBuy572 struct {
}

// ContentQuotaItemBuy573 子结构
type ContentQuotaItemBuy573 struct {
}

// ContentQuotaItemBuy574 子结构
type ContentQuotaItemBuy574 struct {
}

// ContentQuotaItemBuy575 子结构
type ContentQuotaItemBuy575 struct {
}

// ContentQuotaItemBuy576 子结构
type ContentQuotaItemBuy576 struct {
}

// ContentQuotaItemBuy577 子结构
type ContentQuotaItemBuy577 struct {
}

// ContentQuotaItemBuy578 子结构
type ContentQuotaItemBuy578 struct {
}

// ContentQuotaItemBuy579 子结构
type ContentQuotaItemBuy579 struct {
}

// ContentQuotaItemBuy580 子结构
type ContentQuotaItemBuy580 struct {
}

// ContentQuotaItemBuy581 子结构
type ContentQuotaItemBuy581 struct {
}

// ContentQuotaItemBuy582 子结构
type ContentQuotaItemBuy582 struct {
}

// ContentQuotaItemBuy583 子结构
type ContentQuotaItemBuy583 struct {
}

// ContentQuotaItemBuy584 子结构
type ContentQuotaItemBuy584 struct {
}

// ContentQuotaItemBuy585 子结构
type ContentQuotaItemBuy585 struct {
}

// ContentQuotaItemBuy586 子结构
type ContentQuotaItemBuy586 struct {
}

// ContentQuotaItemBuy587 子结构
type ContentQuotaItemBuy587 struct {
}

// ContentQuotaItemBuy588 子结构
type ContentQuotaItemBuy588 struct {
}

// ContentQuotaItemBuy589 子结构
type ContentQuotaItemBuy589 struct {
}

// ContentQuotaItemBuy590 子结构
type ContentQuotaItemBuy590 struct {
}

// ContentQuotaItemBuy591 子结构
type ContentQuotaItemBuy591 struct {
}

// ContentQuotaItemBuy592 子结构
type ContentQuotaItemBuy592 struct {
}

// ContentQuotaItemBuy593 子结构
type ContentQuotaItemBuy593 struct {
}

// ContentQuotaItemBuy594 子结构
type ContentQuotaItemBuy594 struct {
}

// ContentQuotaItemBuy595 子结构
type ContentQuotaItemBuy595 struct {
}

// ContentQuotaItemBuy596 子结构
type ContentQuotaItemBuy596 struct {
}

// ContentQuotaItemBuy597 子结构
type ContentQuotaItemBuy597 struct {
}

// ContentQuotaItemBuy598 子结构
type ContentQuotaItemBuy598 struct {
}

// ContentQuotaItemBuy599 子结构
type ContentQuotaItemBuy599 struct {
}

// ContentQuotaItemBuy600 子结构
type ContentQuotaItemBuy600 struct {
}

// ContentQuotaItemBuy601 子结构
type ContentQuotaItemBuy601 struct {
}

// ContentQuotaItemBuy602 子结构
type ContentQuotaItemBuy602 struct {
}

// ContentQuotaItemBuy603 子结构
type ContentQuotaItemBuy603 struct {
}

// ContentQuotaItemBuy604 子结构
type ContentQuotaItemBuy604 struct {
}

// ContentQuotaItemBuy605 子结构
type ContentQuotaItemBuy605 struct {
}

// ContentQuotaItemBuy606 子结构
type ContentQuotaItemBuy606 struct {
}

// ContentQuotaItemBuy607 子结构
type ContentQuotaItemBuy607 struct {
}

// ContentQuotaItemBuy608 子结构
type ContentQuotaItemBuy608 struct {
}

// ContentQuotaItemBuy609 子结构
type ContentQuotaItemBuy609 struct {
}

// ContentQuotaItemBuy610 子结构
type ContentQuotaItemBuy610 struct {
}

// ContentQuotaItemBuy611 子结构
type ContentQuotaItemBuy611 struct {
}

// ContentQuotaItemBuy612 子结构
type ContentQuotaItemBuy612 struct {
}

// ContentQuotaItemBuy613 子结构
type ContentQuotaItemBuy613 struct {
}

// ContentQuotaItemBuy614 子结构
type ContentQuotaItemBuy614 struct {
}

// ContentQuotaItemBuy615 子结构
type ContentQuotaItemBuy615 struct {
}

// ContentQuotaItemBuy616 子结构
type ContentQuotaItemBuy616 struct {
}

// ContentQuotaItemBuy617 子结构
type ContentQuotaItemBuy617 struct {
}

// ContentQuotaItemBuy618 子结构
type ContentQuotaItemBuy618 struct {
}

// ContentQuotaItemBuy619 子结构
type ContentQuotaItemBuy619 struct {
}

// ContentQuotaItemBuy620 子结构
type ContentQuotaItemBuy620 struct {
}

// ContentQuotaItemBuy621 子结构
type ContentQuotaItemBuy621 struct {
}

// ContentQuotaItemBuy622 子结构
type ContentQuotaItemBuy622 struct {
}

// ContentQuotaItemBuy623 子结构
type ContentQuotaItemBuy623 struct {
}

// ContentQuotaItemBuy624 子结构
type ContentQuotaItemBuy624 struct {
}

// ContentQuotaItemBuy625 子结构
type ContentQuotaItemBuy625 struct {
}

// ContentQuotaItemBuy626 子结构
type ContentQuotaItemBuy626 struct {
}

// ContentQuotaItemBuy627 子结构
type ContentQuotaItemBuy627 struct {
}

// ContentQuotaItemBuy628 子结构
type ContentQuotaItemBuy628 struct {
}

// ContentQuotaItemBuy629 子结构
type ContentQuotaItemBuy629 struct {
}

// ContentQuotaItemBuy630 子结构
type ContentQuotaItemBuy630 struct {
}

// ContentQuotaItemBuy631 子结构
type ContentQuotaItemBuy631 struct {
}

// ContentQuotaItemBuy632 子结构
type ContentQuotaItemBuy632 struct {
}

// ContentQuotaItemBuy633 子结构
type ContentQuotaItemBuy633 struct {
}

// ContentQuotaItemBuy634 子结构
type ContentQuotaItemBuy634 struct {
}

// ContentQuotaItemBuy635 子结构
type ContentQuotaItemBuy635 struct {
}

// ContentQuotaItemBuy636 子结构
type ContentQuotaItemBuy636 struct {
}

// ContentQuotaItemBuy637 子结构
type ContentQuotaItemBuy637 struct {
}

// ContentQuotaItemBuy638 子结构
type ContentQuotaItemBuy638 struct {
}

// ContentQuotaItemBuy639 子结构
type ContentQuotaItemBuy639 struct {
}

// ContentQuotaItemBuy640 子结构
type ContentQuotaItemBuy640 struct {
}

// ContentQuotaItemBuy641 子结构
type ContentQuotaItemBuy641 struct {
}

// ContentQuotaItemBuy642 子结构
type ContentQuotaItemBuy642 struct {
}

// ContentQuotaItemBuy643 子结构
type ContentQuotaItemBuy643 struct {
}

// ContentQuotaItemBuy644 子结构
type ContentQuotaItemBuy644 struct {
}

// ContentQuotaItemBuy645 子结构
type ContentQuotaItemBuy645 struct {
}

// ContentQuotaItemBuy646 子结构
type ContentQuotaItemBuy646 struct {
}

// ContentQuotaItemBuy647 子结构
type ContentQuotaItemBuy647 struct {
}

// ContentQuotaItemBuy648 子结构
type ContentQuotaItemBuy648 struct {
}

// ContentQuotaItemBuy649 子结构
type ContentQuotaItemBuy649 struct {
}

// ContentQuotaItemBuy650 子结构
type ContentQuotaItemBuy650 struct {
}

// ContentQuotaItemBuy651 子结构
type ContentQuotaItemBuy651 struct {
}

// ContentQuotaItemBuy652 子结构
type ContentQuotaItemBuy652 struct {
}

// ContentQuotaItemBuy653 子结构
type ContentQuotaItemBuy653 struct {
}

// ContentQuotaItemBuy654 子结构
type ContentQuotaItemBuy654 struct {
}

// ContentQuotaItemBuy655 子结构
type ContentQuotaItemBuy655 struct {
}

// ContentQuotaItemBuy656 子结构
type ContentQuotaItemBuy656 struct {
}

// ContentQuotaItemBuy657 子结构
type ContentQuotaItemBuy657 struct {
}

// ContentQuotaItemBuy658 子结构
type ContentQuotaItemBuy658 struct {
}

// ContentQuotaItemBuy659 子结构
type ContentQuotaItemBuy659 struct {
}

// ContentQuotaItemBuy660 子结构
type ContentQuotaItemBuy660 struct {
}

// ContentQuotaItemBuy661 子结构
type ContentQuotaItemBuy661 struct {
}

// ContentQuotaItemBuy662 子结构
type ContentQuotaItemBuy662 struct {
}

// ContentQuotaItemBuy663 子结构
type ContentQuotaItemBuy663 struct {
}

// ContentQuotaItemBuy664 子结构
type ContentQuotaItemBuy664 struct {
}

// ContentQuotaItemBuy665 子结构
type ContentQuotaItemBuy665 struct {
}

// ContentQuotaItemBuy666 子结构
type ContentQuotaItemBuy666 struct {
}

// ContentQuotaItemBuy667 子结构
type ContentQuotaItemBuy667 struct {
}

// ContentQuotaItemBuy668 子结构
type ContentQuotaItemBuy668 struct {
}

// ContentQuotaItemBuy669 子结构
type ContentQuotaItemBuy669 struct {
}

// ContentQuotaItemBuy670 子结构
type ContentQuotaItemBuy670 struct {
}

// ContentQuotaItemBuy671 子结构
type ContentQuotaItemBuy671 struct {
}

// ContentQuotaItemBuy672 子结构
type ContentQuotaItemBuy672 struct {
}

// ContentQuotaItemBuy673 子结构
type ContentQuotaItemBuy673 struct {
}

// ContentQuotaItemBuy674 子结构
type ContentQuotaItemBuy674 struct {
}

// ContentQuotaItemBuy675 子结构
type ContentQuotaItemBuy675 struct {
}

// ContentQuotaItemBuy676 子结构
type ContentQuotaItemBuy676 struct {
}

// ContentQuotaItemBuy677 子结构
type ContentQuotaItemBuy677 struct {
}

// ContentQuotaItemBuy678 子结构
type ContentQuotaItemBuy678 struct {
}

// ContentQuotaItemBuy679 子结构
type ContentQuotaItemBuy679 struct {
}

// ContentQuotaItemBuy680 子结构
type ContentQuotaItemBuy680 struct {
}

// ContentQuotaItemBuy681 子结构
type ContentQuotaItemBuy681 struct {
}

// ContentQuotaItemBuy682 子结构
type ContentQuotaItemBuy682 struct {
}

// ContentQuotaItemBuy683 子结构
type ContentQuotaItemBuy683 struct {
}

// ContentQuotaItemBuy684 子结构
type ContentQuotaItemBuy684 struct {
}

// ContentQuotaItemBuy685 子结构
type ContentQuotaItemBuy685 struct {
}

// ContentQuotaItemBuy686 子结构
type ContentQuotaItemBuy686 struct {
}

// ContentQuotaItemBuy687 子结构
type ContentQuotaItemBuy687 struct {
}

// ContentQuotaItemBuy688 子结构
type ContentQuotaItemBuy688 struct {
}

// ContentQuotaItemBuy689 子结构
type ContentQuotaItemBuy689 struct {
}

// ContentQuotaItemBuy690 子结构
type ContentQuotaItemBuy690 struct {
}

// ContentQuotaItemBuy691 子结构
type ContentQuotaItemBuy691 struct {
}

// ContentQuotaItemBuy692 子结构
type ContentQuotaItemBuy692 struct {
}

// ContentQuotaItemBuy693 子结构
type ContentQuotaItemBuy693 struct {
}

// ContentQuotaItemBuy694 子结构
type ContentQuotaItemBuy694 struct {
}

// ContentQuotaItemBuy695 子结构
type ContentQuotaItemBuy695 struct {
}

// ContentQuotaItemBuy696 子结构
type ContentQuotaItemBuy696 struct {
}

// ContentQuotaItemBuy697 子结构
type ContentQuotaItemBuy697 struct {
}

// ContentQuotaItemBuy698 子结构
type ContentQuotaItemBuy698 struct {
}

// ContentQuotaItemBuy699 子结构
type ContentQuotaItemBuy699 struct {
}

// ContentQuotaItemBuy700 子结构
type ContentQuotaItemBuy700 struct {
}

// ContentQuotaDailyContentsReset 子结构
type ContentQuotaDailyContentsReset struct {
}

// ContentQuotaWeeklyContentsReset 子结构
type ContentQuotaWeeklyContentsReset struct {
}

// ContentQuotaSpecificTarget 子结构
type ContentQuotaSpecificTarget struct {
	ModifiableByAdmin         bool `bns:"modifiable-by-admin;max:0;default:n" json:"modifiable-by-admin" xml:"modifiable-by-admin,attr"`
	DetailContentNameByAdmin  ContentQuotaSpecificTargetDetailContentNameByAdmin `bns:"detail-content-name-by-admin;max:0;default:none" json:"detail-content-name-by-admin" xml:"detail-content-name-by-admin,attr"`
}

// ContentQuotaSpecificTargetDetailContentNameByAdmin 枚举类型定义
type ContentQuotaSpecificTargetDetailContentNameByAdmin string

const (
	ContentQuotaSpecificTargetDetailContentNameByAdmin_NONE ContentQuotaSpecificTargetDetailContentNameByAdmin = "none"
	ContentQuotaSpecificTargetDetailContentNameByAdmin_TIME_LIMIT_HEART_BASIC ContentQuotaSpecificTargetDetailContentNameByAdmin = "time-limit-heart-basic"
	ContentQuotaSpecificTargetDetailContentNameByAdmin_TIME_LIMIT_HEART_ITEM ContentQuotaSpecificTargetDetailContentNameByAdmin = "time-limit-heart-item"
)

func (t *ContentQuotaSpecificTargetDetailContentNameByAdmin) UnmarshalText(text []byte) error {
	*t = ContentQuotaSpecificTargetDetailContentNameByAdmin(string(text))
	return nil
}


// ContentQuotaTradeRestrict 子结构
type ContentQuotaTradeRestrict struct {
}

// ContentQuotaMarketTargetedSale 子结构
type ContentQuotaMarketTargetedSale struct {
}

// ContentQuotaFatigability 子结构
type ContentQuotaFatigability struct {
}

// ContentQuotaFatigabilityPccafe 子结构
type ContentQuotaFatigabilityPccafe struct {
}
