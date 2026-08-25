package domain

type CropKind string

const (
	CropRice  CropKind = "水稻"
	CropWheat CropKind = "小麦"
	CropCorn  CropKind = "玉米"
)

type CropRule struct {
	Crop              CropKind
	InspectionDays    int
	PassRateThreshold float64
	MinTemperature    float64
	MaxTemperature    float64
	MinHumidity       float64
	MaxHumidity       float64
}

var cropRules = map[CropKind]CropRule{
	CropRice:  {Crop: CropRice, InspectionDays: 7, PassRateThreshold: 0.85, MinTemperature: 20, MaxTemperature: 30, MinHumidity: 60, MaxHumidity: 90},
	CropWheat: {Crop: CropWheat, InspectionDays: 8, PassRateThreshold: 0.80, MinTemperature: 15, MaxTemperature: 25, MinHumidity: 50, MaxHumidity: 80},
	CropCorn:  {Crop: CropCorn, InspectionDays: 6, PassRateThreshold: 0.75, MinTemperature: 22, MaxTemperature: 32, MinHumidity: 55, MaxHumidity: 85},
}

func RuleForCrop(crop CropKind) (CropRule, bool) {
	rule, ok := cropRules[crop]
	return rule, ok
}

func PublicCropRules() []CropRule {
	return []CropRule{
		cropRules[CropRice],
		cropRules[CropWheat],
		cropRules[CropCorn],
	}
}
