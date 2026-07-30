package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// Города России с координатами
var cities = []struct {
	Name string
	Lon  float64
	Lat  float64
}{
	{"Москва", 37.6173, 55.7558},
	{"Санкт-Петербург", 30.3151, 59.9343},
	{"Казань", 49.1221, 55.7961},
	{"Екатеринбург", 60.5975, 56.8389},
	{"Новосибирск", 82.9204, 55.0084},
	{"Нижний Новгород", 44.0019, 56.2965},
	{"Самара", 50.1500, 53.2001},
	{"Краснодар", 38.9760, 45.0355},
}

// Категории и их атрибуты
type categoryTemplate struct {
	ID         int64
	Name       string
	Attributes map[string]func() string
}

var categories = map[int64]categoryTemplate{
	10: { // Телефоны
		ID: 10, Name: "Телефоны",
		Attributes: map[string]func() string{
			"brand": func() string {
				return gofakeit.RandomString([]string{"Apple", "Samsung", "Xiaomi", "Huawei", "Google"})
			},
			"model":      func() string { return fmt.Sprintf("Model %d", gofakeit.Number(10, 15)) },
			"storage_gb": func() string { return gofakeit.RandomString([]string{"128", "256", "512"}) },
			"condition":  func() string { return gofakeit.RandomString([]string{"new", "like_new", "good", "fair"}) },
		},
	},
	20: { // Автомобили
		ID: 20, Name: "Автомобили",
		Attributes: map[string]func() string{
			"brand":        func() string { return gofakeit.RandomString([]string{"Toyota", "BMW", "Mercedes", "Audi", "Lada"}) },
			"model":        func() string { return gofakeit.CarModel() },
			"year":         func() string { return fmt.Sprintf("%d", gofakeit.Number(2010, 2025)) },
			"mileage_km":   func() string { return fmt.Sprintf("%d", gofakeit.Number(5000, 300000)) },
			"fuel":         func() string { return gofakeit.RandomString([]string{"petrol", "diesel", "hybrid", "electric"}) },
			"transmission": func() string { return gofakeit.RandomString([]string{"manual", "automatic", "robot"}) },
		},
	},
}

type Config struct {
	UsersCount    int
	ListingsCount int
	DBUrl         string
}

type ListingInfo struct {
	ID       uuid.UUID
	SellerID uuid.UUID
}

func main() {
	cfg := Config{}
	flag.IntVar(&cfg.UsersCount, "users", 20, "количество пользователей")
	flag.IntVar(&cfg.ListingsCount, "listings", 200, "количество объявлений")
	flag.StringVar(&cfg.DBUrl, "db", "postgres://postgres:postgres@localhost:5432/avito?sslmode=disable", "строка подключения")
	flag.Parse()

	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		log.Fatalf("не удалось подключиться к БД: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("БД недоступна: %v", err)
	}

	gofakeit.Seed(time.Now().UnixNano())

	ctx := context.Background()

	log.Println("🌱 Начинаем сидирование...")

	userIDs, err := seedUsers(ctx, db, cfg.UsersCount)
	if err != nil {
		log.Fatalf("ошибка сидирования пользователей: %v", err)
	}

	listings, err := seedListings(ctx, db, userIDs, cfg.ListingsCount)
	if err != nil {
		log.Fatalf("ошибка сидирования объявлений: %v", err)
	}

	if err := seedMessages(ctx, db, userIDs, listings); err != nil {
		log.Fatalf("ошибка сидирования сообщений: %v", err)
	}

	log.Printf("✅ Готово! Создано: %d пользователей, %d объявлений", len(userIDs), len(listings))
}

// ============================================
// USERS
// ============================================
func seedUsers(ctx context.Context, db *sql.DB, count int) ([]uuid.UUID, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO users (id, phone, email, password_hash, name, role, is_verified, status)
		VALUES ($1, $2, $3, $4, $5, 'user', true, 'active')
	`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	hashedPw, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("password hash: %w", err)
	}

	ids := make([]uuid.UUID, 0, count)
	for i := 0; i < count; i++ {
		id := uuid.New()
		phone := fmt.Sprintf("+79%09d", gofakeit.Number(100000000, 999999999))
		email := gofakeit.Email()
		name := gofakeit.Name()

		if _, err := stmt.ExecContext(ctx, id, phone, email, hashedPw, name); err != nil {
			return nil, fmt.Errorf("user %d: %w", i, err)
		}
		ids = append(ids, id)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	log.Printf("  👥 Пользователи: %d", count)
	return ids, nil
}

// ============================================
// LISTINGS
// ============================================
func seedListings(ctx context.Context, db *sql.DB, sellerIDs []uuid.UUID, count int) ([]ListingInfo, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO listings (id, seller_id, category_id, title, description, price, currency, city, coordinates, attributes, status, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'RUB', $7, ST_MakePoint($8, $9)::geography, $10::jsonb, 'active', $11)
	`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	listings := make([]ListingInfo, 0, count)
	categoryIDs := []int64{10, 20} // телефоны и авто

	for i := range count {
		id := uuid.New()
		seller := sellerIDs[rand.Intn(len(sellerIDs))]
		catID := categoryIDs[rand.Intn(len(categoryIDs))]
		tpl := categories[catID]

		// Собираем JSON атрибутов
		attrs := make(map[string]string)
		for key, gen := range tpl.Attributes {
			attrs[key] = gen()
		}
		attrsJSON, err := json.Marshal(attrs)
		if err != nil {
			return nil, fmt.Errorf("attrJSON marshal failed: %w", err)
		}

		// Генерируем заголовок и цену в зависимости от категории
		var title string
		var price int64
		switch catID {
		case 10:
			title = fmt.Sprintf("%s %s %sGB", attrs["brand"], attrs["model"], attrs["storage_gb"])
			price = int64(gofakeit.Number(15000, 120000)) * 100 // в копейках
		case 20:
			title = fmt.Sprintf("%s %s %s", attrs["brand"], attrs["model"], attrs["year"])
			price = int64(gofakeit.Number(500000, 8000000)) * 100
		}

		city := cities[rand.Intn(len(cities))]
		// Небольшое смещение координат, чтобы не все точки были в одной
		lon := city.Lon + (rand.Float64()-0.5)*0.1
		lat := city.Lat + (rand.Float64()-0.5)*0.1

		publishedAt := time.Now().Add(-time.Duration(gofakeit.Number(1, 30*24)) * time.Hour)

		_, err = stmt.ExecContext(ctx,
			id, seller, catID,
			title, gofakeit.Paragraph(1, 4, 5, " "),
			price, city.Name, lon, lat,
			attrsJSON, publishedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("listing %d: %w", i, err)
		}
		listings = append(listings, ListingInfo{
			ID:       id,
			SellerID: seller,
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	log.Printf("  📦 Объявления: %d", count)
	return listings, nil
}

// ============================================
// MESSAGES
// ============================================
func seedMessages(ctx context.Context, db *sql.DB, userIDs []uuid.UUID, listings []ListingInfo) error {
	if len(userIDs) < 2 || len(listings) == 0 {
		return nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	chatStmt, err := tx.PrepareContext(ctx, `
		INSERT INTO chats (id, listing_id, buyer_id, seller_id, last_message_at, last_message_preview)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (listing_id, buyer_id, seller_id) DO NOTHING
	`)
	if err != nil {
		return err
	}
	defer chatStmt.Close()

	msgStmt, err := tx.PrepareContext(ctx, `
		INSERT INTO messages (chat_id, sender_id, content, type, created_at)
		VALUES ($1, $2, $3, 'text', $4)
	`)
	if err != nil {
		return err
	}
	defer msgStmt.Close()

	// Создаём 50 случайных диалогов
	chatCount := min(50, len(listings))

	phrases := []string{
		"Здравствуйте, ещё продаёте?",
		"Какая цена последняя?",
		"Можно посмотреть сегодня?",
		"Торг уместен?",
		"Да, в отличном состоянии",
		"Пишите в вотсап",
		"Спасибо, подумаю",
	}

	for range chatCount {
		chatID := uuid.New()
		listing := listings[rand.Intn(len(listings))]

		// Выбираем двух разных пользователей
		seller := listing.SellerID
		buyer := userIDs[rand.Intn(len(userIDs))]
		for buyer == seller {
			buyer = userIDs[rand.Intn(len(userIDs))]
		}

		lastMsg := phrases[rand.Intn(len(phrases))]
		lastAt := time.Now().Add(-time.Duration(gofakeit.Number(1, 48)) * time.Hour)

		res, err := chatStmt.ExecContext(ctx, chatID, listing.ID, buyer, seller, lastAt, lastMsg)
		if err != nil {
			continue
		}
		if rows, _ := res.RowsAffected(); rows == 0 {
			continue
		}

		// 2-5 сообщений в каждом чате
		msgCount := gofakeit.Number(2, 5)
		for j := range msgCount {
			sender := buyer
			if j%2 == 1 {
				sender = seller
			}
			msgTime := lastAt.Add(-time.Duration(msgCount-j) * time.Hour)
			_, _ = msgStmt.ExecContext(ctx, chatID, sender, phrases[rand.Intn(len(phrases))], msgTime)
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("  💬 Чаты: %d", chatCount)
	return nil
}
