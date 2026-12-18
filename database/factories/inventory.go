package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var InventoryItem = factory.New(func(fake *factory.Faker) models.InventoryItem {
	return models.InventoryItem{
		Kind: models.InventoryPriceList, Name: fake.Word(), ArticleNumberType: models.ArticleNumberIan,
		SuggestFor: models.SuggestForBoth, RetailPrice: numeric.FromInt(100), RetailPrices: db.NewJSON([]models.RetailPrice{}),
		SupplyType: models.SupplyGoods,
	}
}).For(Account)
