package db

import (
	"context"
	"database/sql"
	"math/rand"
	"regexp"
	"strings"
)

type product struct {
	name, platform, kind, region, genre string
	year, listCents                     int
	nicknames, description              string
}

// Demo catalogue. Prices, sellers and keys are invented.
var products = []product{
	{"Minecraft: Java & Bedrock Edition", "PC", "Game", "Global", "Sandbox", 2011, 2999, "mc", "Mine, craft and build in an endless world of blocks, alone or with friends."},
	{"Grand Theft Auto V", "PC", "Game", "Global", "Action", 2015, 2999, "gta 5 gta5 gta v", "Three criminals, one sprawling city and a long list of risky heists."},
	{"Grand Theft Auto V", "Xbox", "Game", "Europe", "Action", 2014, 2999, "gta 5 gta5 gta v", "The open-world crime story of Los Santos, for Xbox consoles."},
	{"The Witcher 3: Wild Hunt", "Steam", "Game", "Global", "RPG", 2015, 2999, "witcher iii tw3", "Track monsters and make hard choices across a huge fantasy world."},
	{"The Witcher 3: Blood and Wine", "Steam", "DLC", "Global", "RPG", 2016, 1999, "witcher iii expansion", "A full new region full of vineyards, knights and dark secrets."},
	{"Cyberpunk 2077", "Steam", "Game", "Global", "RPG", 2020, 5999, "cp2077 cyber punk", "Become a mercenary in a neon megacity obsessed with body upgrades."},
	{"Cyberpunk 2077: Phantom Liberty", "Steam", "DLC", "Global", "RPG", 2023, 2999, "cp2077 cyber punk expansion", "A spy-thriller expansion set in a dangerous new district."},
	{"Elden Ring", "Steam", "Game", "Global", "RPG", 2022, 5999, "souls", "Explore a vast, ruined realm where every boss is a real test."},
	{"Elden Ring", "PlayStation", "Game", "Europe", "RPG", 2022, 5999, "souls ps5 ps4", "The acclaimed open-world action RPG, for PlayStation."},
	{"Red Dead Redemption 2", "PC", "Game", "Global", "Action", 2019, 5999, "rdr2 rdr 2", "An outlaw gang runs out of time as the Wild West disappears."},
	{"Hogwarts Legacy", "Steam", "Game", "Europe", "RPG", 2023, 5999, "harry potter", "Attend the famous school of magic as a student in the 1800s."},
	{"Baldur's Gate 3", "Steam", "Game", "Global", "RPG", 2023, 5999, "bg3 baldurs", "A party-based adventure where dice and choices shape the story."},
	{"Stardew Valley", "Steam", "Game", "Global", "Simulation", 2016, 1399, "farm", "Restore your grandfather's farm and get to know the town."},
	{"Hades", "Steam", "Game", "Global", "Action", 2020, 2449, "supergiant roguelike", "Fight your way out of the Underworld, one attempt at a time."},
	{"Hollow Knight", "Steam", "Game", "Global", "Platformer", 2017, 1479, "metroidvania", "Descend into a beautiful, ruined kingdom of insects."},
	{"Terraria", "Steam", "Game", "Global", "Sandbox", 2011, 975, "", "Dig, fight, explore and build in a 2D adventure."},
	{"Among Us", "Steam", "Game", "Global", "Party", 2018, 399, "", "Find the impostor before the impostor finds you."},
	{"Counter-Strike 2 Prime Status", "Steam", "DLC", "Global", "Shooter", 2023, 1449, "cs2 csgo cs go", "Upgrade to Prime matchmaking and item drops."},
	{"Call of Duty: Black Ops 6", "Steam", "Game", "Europe", "Shooter", 2024, 7999, "cod bo6", "A 1990s spy campaign, fast multiplayer and Zombies."},
	{"Call of Duty: Black Ops 6", "Xbox", "Game", "United States", "Shooter", 2024, 7999, "cod bo6", "Campaign, multiplayer and Zombies, for Xbox consoles."},
	{"EA Sports FC 25", "PC", "Game", "Global", "Sports", 2024, 6999, "fifa 25 fc25 football", "Football with clubs, careers and Ultimate Team."},
	{"EA Sports FC 25", "PlayStation", "Game", "Europe", "Sports", 2024, 6999, "fifa 25 fc25 football ps5", "Football with clubs, careers and Ultimate Team, for PlayStation."},
	{"Forza Horizon 5", "Xbox", "Game", "Global", "Racing", 2021, 6999, "fh5 cars", "Race hundreds of cars through a huge open-world Mexico."},
	{"Rocket League Credits 1000", "PC", "DLC", "Global", "Sports", 2020, 999, "rl", "In-game credits for car items and the season pass."},
	{"Sid Meier's Civilization VI", "Steam", "Game", "Global", "Strategy", 2016, 5999, "civ 6 civ6", "Lead a civilization from the Stone Age to the stars."},
	{"Age of Empires IV", "Steam", "Game", "Global", "Strategy", 2021, 3999, "aoe4 aoe 4", "Classic real-time strategy with eight medieval civilizations."},
	{"Cities: Skylines II", "Steam", "Game", "Europe", "Simulation", 2023, 4999, "cs2 city builder", "Plan roads, power and people, then watch your city grow."},
	{"The Sims 4: Seasons", "PC", "DLC", "Global", "Simulation", 2018, 3999, "sims", "Adds weather, holidays and gardening to The Sims 4."},
	{"Resident Evil 4", "Steam", "Game", "Global", "Horror", 2023, 3999, "re4 re 4 biohazard", "A rescue mission goes wrong in a village that is not quite human."},
	{"Dead by Daylight", "Steam", "Game", "Global", "Horror", 2016, 1999, "dbd", "One killer, four survivors, five generators."},
	{"Mario Kart 8 Deluxe", "Nintendo", "Game", "Europe", "Racing", 2017, 5999, "switch mk8", "Chaotic kart racing for the whole family."},
	{"The Legend of Zelda: Tears of the Kingdom", "Nintendo", "Game", "Europe", "Action", 2023, 6999, "switch totk botw", "Explore the land and the sky islands above it."},
	{"Animal Crossing: New Horizons", "Nintendo", "Game", "United States", "Simulation", 2020, 5999, "switch acnh", "Build a relaxed island life at your own pace."},
	{"God of War Ragnarök", "PlayStation", "Game", "Europe", "Action", 2022, 6999, "ragnarok ps5 gow", "A father and son face the end of the Norse world."},
	{"Marvel's Spider-Man 2", "PlayStation", "Game", "United States", "Action", 2023, 6999, "spiderman spider man ps5", "Swing through New York as two different heroes."},
	{"Steam Gift Card 20 EUR", "Steam", "Gift card", "Europe", "Gift cards", 2024, 2000, "wallet top up", "Adds 20 EUR to a Steam wallet."},
	{"Steam Gift Card 50 EUR", "Steam", "Gift card", "Europe", "Gift cards", 2024, 5000, "wallet top up", "Adds 50 EUR to a Steam wallet."},
	{"PlayStation Store Gift Card 20 EUR", "PlayStation", "Gift card", "Lithuania", "Gift cards", 2024, 2000, "psn wallet top up", "Adds 20 EUR to a PlayStation Store wallet."},
	{"PlayStation Store Gift Card 50 USD", "PlayStation", "Gift card", "United States", "Gift cards", 2024, 4700, "psn wallet top up", "Adds 50 USD to a PlayStation Store wallet."},
	{"Xbox Gift Card 25 EUR", "Xbox", "Gift card", "Europe", "Gift cards", 2024, 2500, "microsoft wallet top up", "Adds 25 EUR to a Microsoft account."},
	{"Nintendo eShop Card 25 EUR", "Nintendo", "Gift card", "Europe", "Gift cards", 2024, 2500, "switch wallet top up", "Adds 25 EUR to a Nintendo eShop account."},
	{"Xbox Game Pass Ultimate 1 Month", "Xbox", "Subscription", "Global", "Subscriptions", 2024, 1799, "gamepass", "One month of a rotating library of games."},
	{"PlayStation Plus Essential 12 Months", "PlayStation", "Subscription", "Lithuania", "Subscriptions", 2024, 7199, "ps plus psn", "A year of online play and monthly games."},
	{"Nintendo Switch Online 12 Months", "Nintendo", "Subscription", "Europe", "Subscriptions", 2024, 1999, "nso", "A year of online play and classic games."},
}

var sellers = []struct {
	name   string
	rating float64
	sales  int
}{
	{"PixelPort", 99.1, 48210}, {"KeyHarbor", 98.4, 120533}, {"LootLane", 97.2, 8941},
	{"NordicCodes", 99.6, 15302}, {"QuestVault", 95.8, 2310}, {"ByteBazaar", 96.9, 67120},
	{"AmberKeys", 98.9, 5120}, {"RespawnRetail", 94.7, 910},
}

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.NewReplacer("ö", "o", "'", "").Replace(strings.ToLower(s))
	return strings.Trim(notSlug.ReplaceAllString(s, "-"), "-")
}

func seed(ctx context.Context, tx *sql.Tx) error {
	rng := rand.New(rand.NewSource(42)) // fixed seed: same demo data every time
	var failed error
	exec := func(q string, args ...any) {
		if failed == nil {
			_, failed = tx.ExecContext(ctx, q, args...)
		}
	}
	for _, s := range sellers {
		exec(`INSERT INTO market.sellers(name, rating_percent, sales_count) VALUES ($1,$2,$3)`, s.name, s.rating, s.sales)
	}
	for i, p := range products {
		id := i + 1
		slug := slugify(p.name + " " + p.platform + " " + p.region)
		search := strings.ToLower(p.name + " " + p.nicknames + " " + p.platform)
		exec(`INSERT INTO catalog.products(slug,name,platform,type,region,genre,description,release_year,list_cents,cover_hue,search_text)
		      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
			slug, p.name, p.platform, p.kind, p.region, p.genre, p.description, p.year, p.listCents, (id*67)%360, search)

		// Cheapest price: 15-70% off games, only 2-10% off gift cards.
		off := 0.15 + rng.Float64()*0.55
		if p.kind == "Gift card" {
			off = 0.02 + rng.Float64()*0.08
		}
		base := float64(p.listCents) * (1 - off)
		for n, s := range rng.Perm(len(sellers))[:2+rng.Intn(4)] {
			price := int(base * (1 + float64(n)*(0.02+rng.Float64()*0.05)))
			exec(`INSERT INTO market.offers(product_id,seller_id,price_cents) VALUES ($1,$2,$3)`, id, s+1, price)
		}
		exec(`INSERT INTO sales.product_stats VALUES ($1,$2)`, id, 50+rng.Intn(4000))
	}
	// 25 fake keys per offer.
	exec(`INSERT INTO market.keys(offer_id, code)
	      SELECT o.id, 'DEMO-' || upper(substr(h,1,5) || '-' || substr(h,6,5) || '-' || substr(h,11,5))
	      FROM market.offers o, generate_series(1,25) n, LATERAL (SELECT md5(gen_random_uuid()::text || n || o.id) h) x`)
	// Deals: the 10 biggest discounts on games.
	exec(`INSERT INTO deals.items(product_id, position)
	      SELECT id, row_number() OVER (ORDER BY min_cents::float / list_cents)
	      FROM catalog.product_cards WHERE type = 'Game' ORDER BY min_cents::float / list_cents LIMIT 10`)
	exec(`INSERT INTO content.banners(position,title,subtitle,cta,link,hue) VALUES
	      (1,'Winter key sale','Big worlds, small prices. Up to 70% off games.','Shop the sale','/store?type=Game&sort=discount',190),
	      (2,'Gift cards in seconds','Top up a wallet or save a late present.','See gift cards','/store?type=Gift+card',330),
	      (3,'Great games under €10','Proof that fun is not measured in euros.','Find a bargain','/store?maxPrice=1000&sort=price_asc',45)`)
	exec(`INSERT INTO content.shortcuts(position,label,icon,link) VALUES
	      (1,'Games','🎮','/store?type=Game'),(2,'Gift cards','🎁','/store?type=Gift+card'),(3,'DLC','🧩','/store?type=DLC'),
	      (4,'Subscriptions','🔁','/store?type=Subscription'),(5,'Steam','🖥️','/store?platform=Steam'),(6,'PlayStation','🕹️','/store?platform=PlayStation'),
	      (7,'Xbox','❎','/store?platform=Xbox'),(8,'Nintendo','🍄','/store?platform=Nintendo')`)
	exec(`INSERT INTO content.blocks(position,kind,title,endpoint,link) VALUES
	      (1,'banner','','/api/content/banners',''),
	      (2,'shortcuts','','/api/content/shortcuts',''),
	      (3,'products','Best sellers','/api/sales/best-sellers','/store?sort=popular'),
	      (4,'deals','Deals of the day','/api/deals/today','/store?sort=discount'),
	      (5,'products','Gift cards','/api/catalog/products?type=Gift+card','/store?type=Gift+card'),
	      (6,'products','Under €10','/api/catalog/products?maxPrice=1000&sort=price_asc&pageSize=10','/store?maxPrice=1000&sort=price_asc')`)
	return failed
}
