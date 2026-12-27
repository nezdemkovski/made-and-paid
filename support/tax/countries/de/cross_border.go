package de

import (
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/l10n"

	"app/support/registries"
	"app/support/tax/country"
)

func germanSeller(sellerID string) bool {
	seller, err := registries.ParseVatNo(code.String(), sellerID)
	return err == nil && seller.Country == l10n.TaxCountryCode(code)
}

func NorthernIrelandGoods(on cal.Date, sellerID, buyerID string) bool {
	if on.Year < 2021 || !germanSeller(sellerID) {
		return false
	}
	buyer, err := registries.ParseVatNo(l10n.GB.String(), buyerID)
	if err != nil || buyer.Country.Code() != l10n.XI {
		return false
	}
	_, err = registries.ParseVatNo(l10n.GB.String(), l10n.GB.String()+buyer.Code.String())
	return err == nil
}

func EUIdentifiers(on cal.Date, sellerID, buyerCountry, buyerID string) bool {
	if !germanSeller(sellerID) {
		return false
	}
	buyer, err := registries.ParseVatNo(buyerCountry, buyerID)
	return err == nil && buyer.Country.Code() != code && l10n.Union(l10n.EU).HasMemberOn(on, buyer.Country.Code())
}

func ReverseChargeIDsRequired(on cal.Date, buyerCountry string) bool {
	buyer := l10n.Code(buyerCountry)
	return buyer != code && l10n.Union(l10n.EU).HasMemberOn(on, buyer)
}

func (Germany) AssessGoods(f country.GoodsFacts) country.GoodsDecision {
	d := country.GoodsDecision{AllowedDeclaration: country.VATExport}
	buyer := f.Buyer.String()
	if f.ReverseCharge {
		d.MissingReverseChargeIDs = ReverseChargeIDsRequired(f.On, buyer) && !EUIdentifiers(f.On, f.SellerVATID, buyer, f.BuyerVATID)
		return d
	}
	if f.Buyer == l10n.GB && NorthernIrelandGoods(f.On, f.SellerVATID, f.BuyerVATID) {
		d.CrossBorder = country.VATIntraCommunity
		return d
	}
	d.CrossBorder = f.Treatment(code, l10n.Union(l10n.EU).HasMemberOn(f.On, f.Buyer))
	if d.CrossBorder == country.VATIntraCommunity && !EUIdentifiers(f.On, f.SellerVATID, buyer, f.BuyerVATID) {
		d.CrossBorder = ""
	}
	return d
}
