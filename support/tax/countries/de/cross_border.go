package de

import (
	"github.com/invopop/gobl/l10n"

	"app/support/registries"
	"app/support/tax/country"
)

func germanSeller(sellerID string) bool {
	seller, err := registries.ParseVatNo(code.String(), sellerID)
	return err == nil && seller.Country == l10n.TaxCountryCode(code)
}

func northernIrelandGoods(f country.GoodsFacts) bool {
	if f.On.Year < 2021 || !germanSeller(f.SellerVATID) {
		return false
	}
	buyer, err := registries.ParseVatNo(l10n.GB.String(), f.BuyerVATID)
	if err != nil || buyer.Country.Code() != l10n.XI {
		return false
	}
	_, err = registries.ParseVatNo(l10n.GB.String(), l10n.GB.String()+buyer.Code.String())
	return err == nil
}

func euIdentifiers(f country.GoodsFacts) bool {
	if !germanSeller(f.SellerVATID) {
		return false
	}
	buyer, err := registries.ParseVatNo(f.Buyer.String(), f.BuyerVATID)
	return err == nil && buyer.Country.Code() != code && l10n.Union(l10n.EU).HasMemberOn(f.On, buyer.Country.Code())
}

func (Germany) AssessGoods(f country.GoodsFacts) country.GoodsDecision {
	d := country.GoodsDecision{AllowedDeclaration: country.VATExport}
	member := l10n.Union(l10n.EU).HasMemberOn(f.On, f.Buyer)
	if f.ReverseCharge {
		d.MissingReverseChargeIDs = member && f.Buyer != code && !euIdentifiers(f)
		return d
	}
	if f.Buyer == l10n.GB && northernIrelandGoods(f) {
		d.CrossBorder = country.VATIntraCommunity
		return d
	}
	d.CrossBorder = f.Treatment(code, member)
	if d.CrossBorder == country.VATIntraCommunity && !euIdentifiers(f) {
		d.CrossBorder = ""
	}
	return d
}
