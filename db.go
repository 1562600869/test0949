package main

import (
	"database/sql"
	"errors"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type MenuItem struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Price     int    `json:"price"`
	Available bool   `json:"available"`
}

type Ingredient struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Unit     string `json:"unit"`
	Stock    int    `json:"stock"`
	MinStock int    `json:"min_stock"`
}

type OrderRecord struct {
	ID        int64  `json:"id"`
	MenuID    int64  `json:"menu_id"`
	MenuName  string `json:"menu_name"`
	Quantity  int    `json:"quantity"`
	Date      string `json:"date"`
	TableNo   string `json:"table_no"`
	CreatedAt string `json:"created_at"`
}

type DailyStat struct {
	MenuName  string `json:"menu_name"`
	Quantity  int    `json:"quantity"`
	Total     int    `json:"total"`
}

func InitDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS menu_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		category TEXT NOT NULL CHECK(category IN ('主食','小食','饮品')),
		price INTEGER NOT NULL,
		available INTEGER NOT NULL DEFAULT 1
	);
	CREATE TABLE IF NOT EXISTS ingredients (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		unit TEXT NOT NULL,
		stock INTEGER NOT NULL DEFAULT 0,
		min_stock INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE IF NOT EXISTS order_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		menu_id INTEGER NOT NULL,
		quantity INTEGER NOT NULL,
		date TEXT NOT NULL,
		table_no TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (menu_id) REFERENCES menu_items(id)
	);
	`
	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func ListMenuItems(db *sql.DB) ([]MenuItem, error) {
	rows, err := db.Query("SELECT id, name, category, price, available FROM menu_items ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []MenuItem
	for rows.Next() {
		var m MenuItem
		var avail int
		if err := rows.Scan(&m.ID, &m.Name, &m.Category, &m.Price, &avail); err != nil {
			return nil, err
		}
		m.Available = avail == 1
		items = append(items, m)
	}
	return items, rows.Err()
}

func CreateMenuItem(db *sql.DB, m *MenuItem) error {
	if !isValidCategory(m.Category) {
		return ErrInvalidCategory
	}
	res, err := db.Exec("INSERT INTO menu_items (name, category, price, available) VALUES (?, ?, ?, ?)",
		m.Name, m.Category, m.Price, boolToInt(m.Available))
	if err != nil {
		return err
	}
	m.ID, _ = res.LastInsertId()
	return nil
}

func UpdateMenuItem(db *sql.DB, m *MenuItem) error {
	if !isValidCategory(m.Category) {
		return ErrInvalidCategory
	}
	_, err := db.Exec("UPDATE menu_items SET name=?, category=?, price=?, available=? WHERE id=?",
		m.Name, m.Category, m.Price, boolToInt(m.Available), m.ID)
	return err
}

func DeleteMenuItem(db *sql.DB, id int64) error {
	_, err := db.Exec("DELETE FROM menu_items WHERE id=?", id)
	return err
}

func ListIngredients(db *sql.DB) ([]Ingredient, error) {
	rows, err := db.Query("SELECT id, name, unit, stock, min_stock FROM ingredients ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Ingredient
	for rows.Next() {
		var ig Ingredient
		if err := rows.Scan(&ig.ID, &ig.Name, &ig.Unit, &ig.Stock, &ig.MinStock); err != nil {
			return nil, err
		}
		items = append(items, ig)
	}
	return items, rows.Err()
}

func CreateIngredient(db *sql.DB, ig *Ingredient) error {
	res, err := db.Exec("INSERT INTO ingredients (name, unit, stock, min_stock) VALUES (?, ?, ?, ?)",
		ig.Name, ig.Unit, ig.Stock, ig.MinStock)
	if err != nil {
		return err
	}
	ig.ID, _ = res.LastInsertId()
	return nil
}

func UpdateIngredient(db *sql.DB, ig *Ingredient) error {
	_, err := db.Exec("UPDATE ingredients SET name=?, unit=?, stock=?, min_stock=? WHERE id=?",
		ig.Name, ig.Unit, ig.Stock, ig.MinStock, ig.ID)
	return err
}

func DeleteIngredient(db *sql.DB, id int64) error {
	_, err := db.Exec("DELETE FROM ingredients WHERE id=?", id)
	return err
}

func ListAlertIngredients(db *sql.DB) ([]Ingredient, error) {
	rows, err := db.Query("SELECT id, name, unit, stock, min_stock FROM ingredients WHERE stock < min_stock ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Ingredient
	for rows.Next() {
		var ig Ingredient
		if err := rows.Scan(&ig.ID, &ig.Name, &ig.Unit, &ig.Stock, &ig.MinStock); err != nil {
			return nil, err
		}
		items = append(items, ig)
	}
	return items, rows.Err()
}

func CreateOrder(db *sql.DB, o *OrderRecord) error {
	if o.Quantity <= 0 {
		return ErrInvalidQuantity
	}
	var menuName string
	var available int
	err := db.QueryRow("SELECT name, available FROM menu_items WHERE id=?", o.MenuID).Scan(&menuName, &available)
	if err != nil {
		return err
	}
	if available != 1 {
		return ErrMenuNotAvailable
	}
	o.MenuName = menuName
	if o.Date == "" {
		o.Date = time.Now().Format("2006-01-02")
	}
	o.CreatedAt = time.Now().Format("2006-01-02 15:04:05")

	res, err := db.Exec("INSERT INTO order_records (menu_id, quantity, date, table_no, created_at) VALUES (?, ?, ?, ?, ?)",
		o.MenuID, o.Quantity, o.Date, o.TableNo, o.CreatedAt)
	if err != nil {
		return err
	}
	o.ID, _ = res.LastInsertId()
	return nil
}

func ListOrdersByDate(db *sql.DB, date string) ([]OrderRecord, error) {
	rows, err := db.Query(
		"SELECT o.id, o.menu_id, m.name, o.quantity, o.date, o.table_no, o.created_at FROM order_records o JOIN menu_items m ON o.menu_id=m.id WHERE o.date=? ORDER BY o.created_at DESC",
		date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []OrderRecord
	for rows.Next() {
		var o OrderRecord
		if err := rows.Scan(&o.ID, &o.MenuID, &o.MenuName, &o.Quantity, &o.Date, &o.TableNo, &o.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, o)
	}
	return items, rows.Err()
}

func GetDailyStats(db *sql.DB, date string) ([]DailyStat, error) {
	rows, err := db.Query(
		"SELECT m.name, SUM(o.quantity) as qty, SUM(o.quantity * m.price) as total FROM order_records o JOIN menu_items m ON o.menu_id=m.id WHERE o.date=? GROUP BY o.menu_id ORDER BY qty DESC",
		date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []DailyStat
	for rows.Next() {
		var s DailyStat
		if err := rows.Scan(&s.MenuName, &s.Quantity, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

func GetDailyTotal(db *sql.DB, date string) (int, error) {
	var total sql.NullInt64
	err := db.QueryRow(
		"SELECT COALESCE(SUM(o.quantity * m.price), 0) FROM order_records o JOIN menu_items m ON o.menu_id=m.id WHERE o.date=?",
		date).Scan(&total)
	if err != nil {
		return 0, err
	}
	return int(total.Int64), nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

var (
	ErrInvalidCategory = errors.New("category must be 主食/小食/饮品")
	ErrMenuNotAvailable = errors.New("menu item is not available")
	ErrInvalidQuantity = errors.New("quantity must be a positive integer")
)

func isValidCategory(c string) bool {
	return c == "主食" || c == "小食" || c == "饮品"
}
