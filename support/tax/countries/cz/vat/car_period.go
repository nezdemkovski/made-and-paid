package vat

type CarPeriod struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func CarLimitPeriod() CarPeriod {
	return CarPeriod{From: "2024-01-01", To: "2026-12-31"}
}

func (p CarPeriod) Contains(day string) bool {
	return day >= p.From && day <= p.To
}
