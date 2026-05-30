package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type Server struct {
	DB *sql.DB
}

func (s *Server) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/menu", s.handleMenu)
	mux.HandleFunc("/api/menu/", s.handleMenuItem)
	mux.HandleFunc("/api/ingredients", s.handleIngredients)
	mux.HandleFunc("/api/ingredients/", s.handleIngredientItem)
	mux.HandleFunc("/api/orders", s.handleOrders)
	mux.HandleFunc("/api/alerts", s.handleAlerts)
	mux.HandleFunc("/api/stats/daily", s.handleDailyStats)
	mux.HandleFunc("/", s.handleIndex)

	return mux
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(indexHTML))
}

func (s *Server) handleMenu(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := ListMenuItems(s.DB)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if items == nil {
			items = []MenuItem{}
		}
		writeJSON(w, http.StatusOK, items)

	case http.MethodPost:
		var m MenuItem
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if !isValidCategory(m.Category) {
			writeError(w, http.StatusBadRequest, ErrInvalidCategory.Error())
			return
		}
		if m.Price <= 0 {
			writeError(w, http.StatusBadRequest, "price must be positive")
			return
		}
		if err := CreateMenuItem(s.DB, &m); err != nil {
			if errors.Is(err, ErrInvalidCategory) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, m)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleMenuItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Path[len("/api/menu/"):], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var m MenuItem
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		m.ID = id
		if !isValidCategory(m.Category) {
			writeError(w, http.StatusBadRequest, ErrInvalidCategory.Error())
			return
		}
		if err := UpdateMenuItem(s.DB, &m); err != nil {
			if errors.Is(err, ErrInvalidCategory) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, m)

	case http.MethodDelete:
		if err := DeleteMenuItem(s.DB, id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleIngredients(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := ListIngredients(s.DB)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if items == nil {
			items = []Ingredient{}
		}
		writeJSON(w, http.StatusOK, items)

	case http.MethodPost:
		var ig Ingredient
		if err := json.NewDecoder(r.Body).Decode(&ig); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := CreateIngredient(s.DB, &ig); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, ig)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleIngredientItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Path[len("/api/ingredients/"):], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var ig Ingredient
		if err := json.NewDecoder(r.Body).Decode(&ig); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		ig.ID = id
		if err := UpdateIngredient(s.DB, &ig); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, ig)

	case http.MethodDelete:
		if err := DeleteIngredient(s.DB, id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		date := r.URL.Query().Get("date")
		if date == "" {
			date = time.Now().Format("2006-01-02")
		}
		items, err := ListOrdersByDate(s.DB, date)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if items == nil {
			items = []OrderRecord{}
		}
		writeJSON(w, http.StatusOK, items)

	case http.MethodPost:
		var o OrderRecord
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if o.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, ErrInvalidQuantity.Error())
			return
		}
		if o.TableNo == "" {
			writeError(w, http.StatusBadRequest, "table_no is required")
			return
		}
		if err := CreateOrder(s.DB, &o); err != nil {
			if errors.Is(err, ErrInvalidQuantity) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			if errors.Is(err, ErrMenuNotAvailable) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			if errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusBadRequest, "menu item not found")
				return
			}
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, o)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	items, err := ListAlertIngredients(s.DB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []Ingredient{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleDailyStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	stats, err := GetDailyStats(s.DB, date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	total, err := GetDailyTotal(s.DB, date)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if stats == nil {
		stats = []DailyStat{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"date":    date,
		"total":   total,
		"details": stats,
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func formatPrice(cents int) string {
	yuan := cents / 100
	fen := cents % 100
	return fmt.Sprintf("%d.%02d", yuan, fen)
}
