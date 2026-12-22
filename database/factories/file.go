package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var File = factory.New(func(fake *factory.Faker) models.File {
	return models.File{
		Name: fake.Word() + ".pdf", MimeType: "application/pdf", Size: int64(fake.Number(1, 4096)), Path: "files/" + fake.Unique().Slug() + ".pdf",
	}
}).For(Account)

func InInbox(_ *factory.Faker, file *models.File) {
	status := models.InboxFileNew
	file.InboxStatus = &status
}
