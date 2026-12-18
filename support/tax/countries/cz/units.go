package cz

import (
	"strings"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
)

var unitKeys = map[string]cbc.Key{
	"ks": org.UnitPiece, "kus": org.UnitPiece, "kusy": org.UnitPiece,
	"h": org.UnitHour, "hod": org.UnitHour, "hodina": org.UnitHour, "hodiny": org.UnitHour,
	"min": org.UnitMinute,
	"den": org.UnitDay, "dny": org.UnitDay, "dní": org.UnitDay,
	"týden": org.UnitWeek,
	"měs":   org.UnitMonth, "měsíc": org.UnitMonth,
	"rok": org.UnitYear,
	"kg":  org.UnitKilogram, "g": org.UnitGram, "t": org.UnitMetricTon,
	"m": org.UnitMetre, "km": org.UnitKilometre, "m2": org.UnitSquareMetre, "m²": org.UnitSquareMetre, "m3": org.UnitCubicMetre, "m³": org.UnitCubicMetre,
	"l":   org.UnitLitre,
	"kwh": org.UnitKilowattHour,
	"bal": org.UnitBulkPack, "sada": org.UnitSet, "pár": org.UnitPair,
}

var unitNames = map[cbc.Key]string{
	org.UnitPiece: "ks", org.UnitHour: "hod", org.UnitMinute: "min", org.UnitDay: "den", org.UnitWeek: "týden", org.UnitMonth: "měs",
	org.UnitYear: "rok", org.UnitBulkPack: "bal", org.UnitSet: "sada", org.UnitPair: "pár",
}

func normalUnit(name string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(name)), ".")
}

func (Czechia) UnitKey(name string) (cbc.Key, bool) {
	k, ok := unitKeys[normalUnit(name)]
	return k, ok
}

func (Czechia) UnitName(key cbc.Key) (string, bool) {
	n, ok := unitNames[key]
	return n, ok
}
