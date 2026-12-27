package country

import (
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/l10n"
)

type GoodsFacts struct {
	On            cal.Date
	Buyer         l10n.Code
	BuyerVATID    string
	SellerVATID   string
	ReverseCharge bool
}

type GoodsDecision struct {
	CrossBorder             VATTreatment
	AllowedDeclaration      VATTreatment
	MissingReverseChargeIDs bool
	Automatic               bool
}

type GoodsProvider interface {
	Country
	AssessGoods(GoodsFacts) GoodsDecision
}

func (f GoodsFacts) Treatment(issuer l10n.Code, buyerInEU bool) VATTreatment {
	if f.ReverseCharge || f.Buyer == "" || f.Buyer == issuer {
		return ""
	}
	if !buyerInEU || !l10n.Union(l10n.EU).HasMemberOn(f.On, issuer) {
		return VATExport
	}
	if f.BuyerVATID == "" {
		return ""
	}
	return VATIntraCommunity
}

func (d GoodsDecision) Line(declared VATTreatment) VATTreatment {
	if d.Automatic {
		return d.CrossBorder
	}
	if declared == d.CrossBorder || declared == d.AllowedDeclaration {
		return declared
	}
	return ""
}
