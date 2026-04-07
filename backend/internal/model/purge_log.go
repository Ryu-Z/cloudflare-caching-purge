package model

import "time"

type PurgeLog struct {
	ID         int64     `json:"id"`
	Operator   string    `json:"operator"`
	Domain     string    `json:"domain"`
	RuleName   string    `json:"ruleName"`
	RuleLabel  string    `json:"ruleLabel"`
	PurgeType  string    `json:"purgeType"`
	Payload    string    `json:"payload"`
	CFResponse string    `json:"cfResponse"`
	Status     string    `json:"status"`
	ErrorMsg   string    `json:"errorMessage"`
	CreatedAt  time.Time `json:"createdAt"`
}
