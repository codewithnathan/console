package main

import (
	"time"

	"github.com/fydemy/console"
)

type User struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Active   bool      `json:"active"`
	JoinDate time.Time `json:"join_date"`
}

type Product struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

func main() {
	console.Log("Hello guys")
	console.Log(42)
	console.Log(3.14159)
	console.Log(true)
	console.Log(false)
	console.Log(nil)
	console.Log(time.Now())

	console.Log("Hi", true, 81, nil)

	user := User{
		ID:       1,
		Name:     "John Doe",
		Email:    "john@example.com",
		Active:   true,
		JoinDate: time.Now(),
	}

	console.Info("\n=== Demo console.Table ===")

	users := []User{
		{1, "John Doe", "john@example.com", true, time.Now().AddDate(-1, 0, 0)},
		{2, "Jane Smith", "jane@example.com", true, time.Now().AddDate(0, -6, 0)},
		{3, "Bob Johnson", "bob@example.com", false, time.Now().AddDate(0, -2, 0)},
		{4, "Alice Brown", "alice@example.com", true, time.Now().AddDate(0, -1, 0)},
	}

	console.Table(users)

	console.Log(user)

	products := []Product{
		{"Laptop", 999.99, 10},
		{"Mouse", 29.99, 50},
		{"Keyboard", 79.99, 25},
	}

	console.Table(products)

	console.Info("\n=== Simple table slicing ===")
	numbers := []int{1, 2, 3, 4, 5}
	console.Table(numbers)

	console.Info("\n=== Additional Demo method ===")

	console.Success("Operation completed successfully!")
	console.Warn("This is a warning message")
	console.Error("Something went wrong!")

	console.Info(numbers, user)

	debugData := map[string]interface{}{
		"user_id":   123,
		"action":    "login",
		"timestamp": time.Now(),
		"metadata": map[string]string{
			"ip":         "192.168.1.1",
			"user_agent": "Mozilla/5.0...",
		},
	}

	console.Debug("User Login Event", debugData)
}
