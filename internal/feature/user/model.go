// Package user — это одна «фича» целиком: модель, работа с БД,
// бизнес-логика и HTTP-слой лежат рядом в одной папке.
// В этом суть feature-first: чтобы понять/поменять пользователей —
// открываешь один пакет, а не бегаешь по слоям всего проекта.
package user

import "time"

// User — доменная модель. Так пользователь выглядит внутри приложения.
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateInput — данные, которые приходят снаружи для создания пользователя.
// Отдельный тип от User: клиент не задаёт id и created_at.
type CreateInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
