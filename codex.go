package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"


)

type codexItem struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	GitHubURL string    `json:"github_url"`
	Purpose   string    `json:"purpose"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func codexCollectionHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if db == nil {
			http.Error(w, "database not configured", http.StatusServiceUnavailable)
			return
		}
		switch r.Method {
		case http.MethodGet:
			rows, err := db.Query(context.Background(), "SELECT id,title,content,github_url,purpose,tags,created_at,updated_at FROM codex.items ORDER BY id DESC")
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			defer rows.Close()
			items := []codexItem{}
			for rows.Next() {
				var it codexItem
				if err := rows.Scan(&it.ID, &it.Title, &it.Content, &it.GitHubURL, &it.Purpose, &it.Tags, &it.CreatedAt, &it.UpdatedAt); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				items = append(items, it)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
		case http.MethodPost:
			var in struct {
				Title     string   `json:"title"`
				Content   string   `json:"content"`
				GitHubURL string   `json:"github_url"`
				Purpose   string   `json:"purpose"`
				Tags      []string `json:"tags"`
			}
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			if in.Title == "" {
				http.Error(w, "title required", http.StatusBadRequest)
				return
			}
			var it codexItem
			err := db.QueryRow(context.Background(), "INSERT INTO codex.items (title,content,github_url,purpose,tags) VALUES ($1,$2,$3,$4,$5) RETURNING id,title,content,github_url,purpose,tags,created_at,updated_at", in.Title, in.Content, in.GitHubURL, in.Purpose, in.Tags).Scan(&it.ID, &it.Title, &it.Content, &it.GitHubURL, &it.Purpose, &it.Tags, &it.CreatedAt, &it.UpdatedAt)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(it)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func codexItemHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if db == nil {
			http.Error(w, "database not configured", http.StatusServiceUnavailable)
			return
		}
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodGet:
			var it codexItem
			err := db.QueryRow(context.Background(), "SELECT id,title,content,github_url,purpose,tags,created_at,updated_at FROM codex.items WHERE id=$1", id).Scan(&it.ID, &it.Title, &it.Content, &it.GitHubURL, &it.Purpose, &it.Tags, &it.CreatedAt, &it.UpdatedAt)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(it)
		case http.MethodPut:
			var in struct {
				Title     string   `json:"title"`
				Content   string   `json:"content"`
				GitHubURL string   `json:"github_url"`
				Purpose   string   `json:"purpose"`
				Tags      []string `json:"tags"`
			}
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			var it codexItem
			err := db.QueryRow(context.Background(), "UPDATE codex.items SET title=$1,content=$2,github_url=$3,purpose=$4,tags=$5,updated_at=now() WHERE id=$6 RETURNING id,title,content,github_url,purpose,tags,created_at,updated_at", in.Title, in.Content, in.GitHubURL, in.Purpose, in.Tags, id).Scan(&it.ID, &it.Title, &it.Content, &it.GitHubURL, &it.Purpose, &it.Tags, &it.CreatedAt, &it.UpdatedAt)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			_ = json.NewEncoder(w).Encode(it)
		case http.MethodDelete:
			ct, err := db.Exec(context.Background(), "DELETE FROM codex.items WHERE id=$1", id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"deleted": ct.RowsAffected()})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

