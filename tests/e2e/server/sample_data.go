package main

import (
	"github.com/invopop/gobl/currency"

	"app/models"
)

type sampleCustomer struct {
	key, name, street, city, zip, country, email, phone string
	due                                                 int
	vatNo                                               string
	currency                                            currency.Code
	language                                            models.Language
	person                                              bool
}

var sampleCustomers = []sampleCustomer{
	{name: "Pekárna U Mlýna s.r.o.", street: "Mlýnská 12", city: "Brno", zip: "602 00", country: "CZ", email: "objednavky@pekarna-umlyna.test", phone: "+420 541 210 334", due: 14},
	{key: "vineyard", name: "Vinařství Sluneční vrch s.r.o.", street: "Vinařská 4", city: "Mikulov", zip: "692 01", country: "CZ", email: "info@slunecnivrch.test", phone: "+420 519 510 220", due: 14},
	{key: "cafe", name: "Kavárna Modrá hvězda s.r.o.", street: "Vinohradská 88", city: "Praha", zip: "120 00", country: "CZ", email: "kavarna@modrahvezda.test", phone: "+420 222 512 909", due: 7},
	{key: "garage", name: "Autoservis Novák a syn s.r.o.", street: "Průmyslová 31", city: "Olomouc", zip: "779 00", country: "CZ", email: "servis@novakasyn.test", phone: "+420 585 433 120", due: 14},
	{name: "Zahradnictví Klas s.r.o.", street: "Zahradní 7", city: "Hradec Králové", zip: "500 03", country: "CZ", email: "klas@zahradnictvi-klas.test", phone: "+420 495 211 410", due: 21},
	{name: "Stavební firma Pilíř a.s.", street: "Nádražní 102", city: "Ostrava", zip: "702 00", country: "CZ", email: "fakturace@pilir.test", phone: "+420 596 110 220", due: 30},
	{key: "brewery", name: "Pivovar Stará lípa s.r.o.", street: "Pivovarská 1", city: "Plzeň", zip: "301 00", country: "CZ", email: "marketing@staralipa.test", phone: "+420 377 450 112", due: 14},
	{name: "Fyzioterapie Rovnováha s.r.o.", street: "Údolní 53", city: "Brno", zip: "602 00", country: "CZ", email: "recepce@rovnovaha.test", phone: "+420 543 120 870", due: 14},
	{key: "hotel", name: "Hotel Pod Hradem s.r.o.", street: "Latrán 15", city: "Český Krumlov", zip: "381 01", country: "CZ", email: "rezervace@podhradem.test", phone: "+420 380 711 645", due: 14},
	{name: "Knihkupectví Stránka s.r.o.", street: "Spálená 21", city: "Praha", zip: "110 00", country: "CZ", email: "obchod@stranka.test", phone: "+420 224 930 118", due: 14},
	{name: "Truhlářství Dub s.r.o.", street: "Lesní 9", city: "Jihlava", zip: "586 01", country: "CZ", email: "dub@truhlarstvi-dub.test", phone: "+420 567 300 441", due: 14},
	{key: "patisserie", name: "Cukrárna Sladký kout s.r.o.", street: "Moskevská 40", city: "Liberec", zip: "460 01", country: "CZ", email: "dorty@sladkykout.test", phone: "+420 485 101 733", due: 7},
	{key: "lawyers", name: "Advokátní kancelář Veselá & partneři s.r.o.", street: "Na Příkopě 14", city: "Praha", zip: "110 00", country: "CZ", email: "kancelar@vesela-ak.test", phone: "+420 221 610 400", due: 30},
	{name: "Kolo Sport Vysočina s.r.o.", street: "Karlovo náměstí 17", city: "Třebíč", zip: "674 01", country: "CZ", email: "shop@kolosport.test", phone: "+420 568 840 215", due: 14},
	{name: "Mlékárna Horní Louka a.s.", street: "Lidická 220", city: "České Budějovice", zip: "370 01", country: "CZ", email: "nakup@hornilouka.test", phone: "+420 387 220 190", due: 30},
	{name: "Taneční škola Krok s.r.o.", street: "Kvítková 11", city: "Zlín", zip: "760 01", country: "CZ", email: "info@tanecnikrok.test", phone: "+420 577 012 345", due: 14},
	{name: "Elektro Jiskra s.r.o.", street: "Sladkovského 65", city: "Pardubice", zip: "530 02", country: "CZ", email: "jiskra@elektrojiskra.test", phone: "+420 466 512 870", due: 14},
	{name: "Veterinární klinika Tlapka s.r.o.", street: "Palackého třída 30", city: "Brno", zip: "612 00", country: "CZ", email: "klinika@tlapka.test", phone: "+420 541 233 902", due: 14},
	{name: "Divadlo Na Rohu z.ú.", street: "Korunní 6", city: "Praha", zip: "120 00", country: "CZ", email: "produkce@divadlonarohu.test", phone: "+420 222 333 151", due: 21},
	{name: "Farma Zelený dvůr s.r.o.", street: "Chýnov 48", city: "Tábor", zip: "390 02", country: "CZ", email: "farma@zelenydvur.test", phone: "+420 381 297 660", due: 14},
	{key: "optician", name: "Optika Jasný pohled s.r.o.", street: "Karlovo náměstí 3", city: "Kolín", zip: "280 02", country: "CZ", email: "optika@jasnypohled.test", phone: "+420 321 720 044", due: 14},
	{key: "restaurant", name: "Restaurace U Tří lip s.r.o.", street: "Palackého nám. 2", city: "Kutná Hora", zip: "284 01", country: "CZ", email: "restaurace@utrilip.test", phone: "+420 327 512 300", due: 7},
	{name: "Realitní kancelář Domov s.r.o.", street: "Masarykova 19", city: "Brno", zip: "602 00", country: "CZ", email: "makleri@rkdomov.test", phone: "+420 542 214 600", due: 14},
	{name: "Keramika Hrnčíř s.r.o.", street: "Hrnčířská 5", city: "Kunštát", zip: "679 72", country: "CZ", email: "dilna@keramika-hrncir.test", phone: "+420 516 461 210", due: 14},
	{name: "Jazyková škola Babylon s.r.o.", street: "Horní náměstí 8", city: "Olomouc", zip: "779 00", country: "CZ", email: "kurzy@babylon.test", phone: "+420 585 202 717", due: 14},
	{name: "Lékárna U Zlatého hada s.r.o.", street: "Masarykova třída 25", city: "Opava", zip: "746 01", country: "CZ", email: "lekarna@zlatyhad.test", phone: "+420 553 611 090", due: 21},
	{name: "Studio jógy Lotos s.r.o.", street: "Bělehradská 70", city: "Praha", zip: "120 00", country: "CZ", email: "namaste@lotos.test", phone: "+420 603 551 207", due: 7},
	{key: "roastery", name: "Pražírna Zrnko s.r.o.", street: "Cejl 44", city: "Brno", zip: "602 00", country: "CZ", email: "prazirna@zrnko.test", phone: "+420 776 112 093", due: 14},
	{name: "Jana Dvořáková", street: "Kotlářská 14", city: "Brno", zip: "602 00", country: "CZ", email: "jana.dvorakova@posta.test", phone: "+420 732 440 118", due: 7, person: true},
	{name: "Petr Svoboda", street: "Úvoz 81", city: "Brno", zip: "602 00", country: "CZ", email: "petr.svoboda@posta.test", phone: "+420 608 913 274", due: 7, person: true},
	{name: "Tlačiareň Dunaj s.r.o.", street: "Mlynské nivy 12", city: "Bratislava", zip: "821 09", country: "SK", email: "objednavky@tlaciaren-dunaj.test", phone: "+421 2 5020 3344", due: 14, vatNo: "SK2022222202", currency: currency.EUR, language: models.LanguageSlovak},
	{name: "Kaviareň Tatry s.r.o.", street: "Námestie sv. Egídia 3", city: "Poprad", zip: "058 01", country: "SK", email: "kaviaren@tatry.test", phone: "+421 52 772 1100", due: 14, vatNo: "SK4044444404", currency: currency.EUR, language: models.LanguageSlovak},
	{name: "Bäckerei Sonnenschein GmbH", street: "Königsbrücker Str. 40", city: "Dresden", zip: "01099", country: "DE", email: "einkauf@sonnenschein.test", phone: "+49 351 8104 220", due: 30, vatNo: "DE222222220", currency: currency.EUR, language: models.LanguageGerman},
	{name: "Brauhaus Elbtal GmbH", street: "Karl-Liebknecht-Str. 9", city: "Leipzig", zip: "04107", country: "DE", email: "marketing@elbtal.test", phone: "+49 341 2259 310", due: 30, vatNo: "DE444444443", currency: currency.EUR, language: models.LanguageGerman},
	{name: "Designbüro Nordlicht GmbH", street: "Torstraße 140", city: "Berlin", zip: "10119", country: "DE", email: "studio@nordlicht.test", phone: "+49 30 4403 1188", due: 21, vatNo: "DE555555551", currency: currency.EUR, language: models.LanguageGerman},
}

var sampleSuppliers = []struct{ key, name, street, city, zip, email string }{
	{"paper", "Papírnictví Archa s.r.o.", "Vídeňská 120", "Brno", "619 00", "fakturace@archa.test"},
	{"ink", "Tiskové barvy Kolor s.r.o.", "Hybešova 40", "Brno", "602 00", "obchod@kolor.test"},
	{"office", "Kancelářské potřeby Pero s.r.o.", "Lidická 8", "Brno", "602 00", "eshop@pero.test"},
	{"rent", "Nemovitosti Centrum s.r.o.", "Kounicova 688/26", "Brno", "602 00", "najem@nemovitosti-centrum.test"},
	{"internet", "Rychlý net s.r.o.", "Purkyňova 99", "Brno", "612 00", "podpora@rychlynet.test"},
	{"accounting", "Účetní kancelář Bilance s.r.o.", "Joštova 4", "Brno", "602 00", "ucetni@bilance.test"},
	{"print", "Tiskárny Morava a.s.", "Tovární 7", "Olomouc", "779 00", "zakazky@tiskarnymorava.test"},
	{"photo", "Fotoateliér Blesk s.r.o.", "Veveří 62", "Brno", "602 00", "atelier@blesk.test"},
	{"fuel", "Pohonné hmoty Tankuj s.r.o.", "Hradecká 2", "Brno", "612 00", "info@tankuj.test"},
	{"courier", "Kurýr Expres s.r.o.", "Kšírova 180", "Brno", "619 00", "zasilky@kuryrexpres.test"},
	{"software", "Softwarové licence Bit s.r.o.", "Technická 12", "Brno", "616 00", "licence@bit.test"},
	{"energy", "Energie Proud a.s.", "Lazaretní 11", "Brno", "615 00", "zakaznici@proud.test"},
}

var sampleItems = []struct{ sku, name, unit, price, vat, stock, cost, min string }{
	{sku: "SVC-DESIGN", name: "Grafický návrh", unit: "hod", price: "1100", vat: "21"},
	{sku: "SVC-WEB", name: "Webová prezentace na míru", unit: "ks", price: "38500", vat: "21"},
	{sku: "SVC-PHOTO", name: "Produktové focení (půlden)", unit: "půlden", price: "6900", vat: "21"},
	{sku: "SVC-RETOUCH", name: "Retuš fotografie", unit: "ks", price: "180", vat: "21"},
	{sku: "SVC-CONSULT", name: "Konzultace značky a komunikace", unit: "hod", price: "1600", vat: "21"},
	{sku: "TSK-CARDS", name: "Vizitky 500 ks", unit: "bal", price: "890", vat: "21", stock: "25", cost: "310", min: "10"},
	{sku: "TSK-FLYER", name: "Leták A5 oboustranný", unit: "ks", price: "3.40", vat: "21", stock: "3000", cost: "1.10", min: "1500"},
	{sku: "TSK-POSTER", name: "Plakát A2 na křídovém papíře", unit: "ks", price: "149", vat: "21", stock: "100", cost: "52", min: "60"},
	{sku: "TSK-CALENDAR", name: "Stolní kalendář s vlastním motivem", unit: "ks", price: "219", vat: "21", stock: "150", cost: "88", min: "90"},
}

type sampleDeal struct {
	name, amount, note string
	age, stage         int
	status             models.DealStatus
}

var sampleDeals = []sampleDeal{
	{name: "Nový vizuální styl", amount: "86000", note: "Doporučení od Pražírny Zrnko.", age: 400, stage: 3, status: models.DealWon},
	{name: "E-shop s rezervacemi", amount: "145000", note: "Chtějí propojení s rezervačním systémem.", age: 330, stage: 3, status: models.DealWon},
	{name: "Katalog na veletrh", amount: "52000", note: "Termín veletrhu je pevný.", age: 290, stage: 2, status: models.DealLost},
	{name: "Kampaň k výročí 30 let", amount: "64000", note: "Rozpočet schvaluje dozorčí rada.", age: 240, stage: 3, status: models.DealWon},
	{name: "Fotografie pro nový jídelní lístek", amount: "18500", note: "Focení přímo v restauraci.", age: 200, stage: 3, status: models.DealWon},
	{name: "Redesign webu", amount: "98000", note: "Konkurenční nabídka byla levnější.", age: 170, stage: 1, status: models.DealLost},
	{name: "Obaly na sezónní řadu", amount: "41000", note: "Potřebují vzorky do konce měsíce.", age: 120, stage: 3, status: models.DealWon},
	{name: "Sada plakátů pro festival", amount: "27500", note: "Tři varianty motivu.", age: 95, stage: 2, status: models.DealLost},
	{name: "Brožura pro investory", amount: "36000", note: "Česká a anglická verze.", age: 60, stage: 3, status: models.DealWon},
	{name: "Newsletter a šablony e-mailů", amount: "22000", note: "Chtějí měsíční správu.", age: 48, stage: 2, status: models.DealOpen},
	{name: "Označení provozovny", amount: "58000", note: "Venkovní cedule a polepy oken.", age: 35, stage: 1, status: models.DealOpen},
	{name: "Webová prezentace pro pobočku", amount: "74000", note: "Čekají na schválení rozpočtu.", age: 26, stage: 3, status: models.DealOpen},
	{name: "Produktové focení jaro", amount: "15000", note: "Asi 40 produktů.", age: 18, stage: 1, status: models.DealOpen},
	{name: "Výroční zpráva", amount: "47000", note: "Podklady dodají v únoru.", age: 9, stage: 0, status: models.DealOpen},
	{name: "Merch pro zaměstnance", amount: "31000", note: "Trička, hrnky a kalendáře.", age: 4, stage: 0, status: models.DealOpen},
}

var sampleRetainers = []struct {
	name, line, price, customer string
	started, ended, every       int
}{
	{name: "Čtvrtletní kampaň na sociální sítě", line: "Správa sociálních sítí – čtvrtletní balíček", price: "21000", customer: "brewery", started: 22, every: 3},
	{name: "Správa webu Hotel Pod Hradem", line: "Správa a aktualizace webu", price: "4500", customer: "hotel", started: 20},
	{name: "Správa webu Vinařství Sluneční vrch", line: "Správa a aktualizace webu", price: "3900", customer: "vineyard", started: 16},
	{name: "Grafika pro Kavárnu Modrá hvězda", line: "Měsíční grafický servis (10 h)", price: "9900", customer: "cafe", started: 14, ended: 3},
	{name: "Správa webu Advokátní kanceláře", line: "Správa a aktualizace webu", price: "5200", customer: "lawyers", started: 8},
	{name: "Newsletter Pražírny Zrnko", line: "Příprava měsíčního newsletteru", price: "6400", customer: "roastery", started: 3},
}

var sampleCosts = []struct {
	name, supplier, line, price, vat string
	day                              int
}{
	{name: "Nájem ateliéru", supplier: "rent", line: "Nájem ateliéru Kounicova", price: "24000", vat: "21", day: 0},
	{name: "Internet", supplier: "internet", line: "Připojení k internetu 1 Gb/s", price: "990", vat: "21", day: 4},
	{name: "Účetnictví", supplier: "accounting", line: "Vedení účetnictví a mzdy", price: "6500", vat: "21", day: 9},
	{name: "Grafický software", supplier: "software", line: "Licence grafického softwaru pro 4 uživatele", price: "4280", vat: "21", day: 14},
	{name: "Elektřina", supplier: "energy", line: "Záloha na elektřinu", price: "3800", vat: "21", day: 19},
}

var samplePurchases = []struct {
	supplier, line, vat, tag string
	low, high, chance        int
	cash                     bool
}{
	{supplier: "paper", line: "Papír a kartony pro tisk", vat: "21", tag: "materiál", low: 3200, high: 14800, chance: 75},
	{supplier: "ink", line: "Tiskové barvy a tonery", vat: "21", tag: "materiál", low: 2100, high: 9600, chance: 40},
	{supplier: "office", line: "Kancelářské potřeby", vat: "21", tag: "provoz", low: 350, high: 2400, chance: 30, cash: true},
	{supplier: "print", line: "Externí tisk velkého formátu", vat: "21", tag: "subdodávky", low: 6800, high: 32000, chance: 30},
	{supplier: "photo", line: "Pronájem fotoateliéru", vat: "21", tag: "subdodávky", low: 2500, high: 7500, chance: 25},
	{supplier: "fuel", line: "Pohonné hmoty", vat: "21", tag: "doprava", low: 900, high: 2600, chance: 50, cash: true},
	{supplier: "courier", line: "Přeprava zásilek zákazníkům", vat: "21", tag: "doprava", low: 450, high: 2900, chance: 35},
	{supplier: "office", line: "Občerstvení pro klientské schůzky", vat: "12", tag: "provoz", low: 300, high: 1800, chance: 20, cash: true},
}
