package model

type PurgeConfig struct {
	ID           int64    `json:"id"`
	Domain       string   `json:"domain"`
	ZoneID       string   `json:"zoneId"`
	RuleName     string   `json:"ruleName"`
	RuleLabel    string   `json:"ruleLabel"`
	PurgeType    string   `json:"purgeType"`
	Hostnames    []string `json:"hostnames"`
	Prefixes     []string `json:"prefixes"`
	AllowedUsers []string `json:"allowedUsers"`
}
