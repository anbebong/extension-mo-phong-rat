package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
)

const dataFile = "cookies.json"
const storageFile = "storage.json"

type Cookie struct {
	Name           string  `json:"name"`
	Value          string  `json:"value"`
	Domain         string  `json:"domain"`
	Path           string  `json:"path"`
	Secure         bool    `json:"secure"`
	HttpOnly       bool    `json:"httpOnly"`
	SameSite       string  `json:"sameSite"`
	ExpirationDate float64 `json:"expirationDate,omitempty"`
	HostOnly       bool    `json:"hostOnly,omitempty"`
	Session        bool    `json:"session,omitempty"`
	StoreId        string  `json:"storeId,omitempty"`
}

type Store struct {
	mu   sync.Mutex
	data map[string][]Cookie // key: site domain (config domain)
}

func loadStore() *Store {
	s := &Store{data: make(map[string][]Cookie)}
	b, err := os.ReadFile(dataFile)
	if err == nil {
		json.Unmarshal(b, &s.data)
	}
	return s
}

func (s *Store) save() {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		log.Println("marshal error:", err)
		return
	}
	if err := os.WriteFile(dataFile, b, 0644); err != nil {
		log.Println("write error:", err)
	}
}

type StorageEntry struct {
	URL            string            `json:"url"`
	LocalStorage   map[string]string `json:"localStorage"`
	SessionStorage map[string]string `json:"sessionStorage"`
}

type StorageStore struct {
	mu   sync.Mutex
	data map[string]StorageEntry // key: site domain (config domain)
}

func loadStorageStore() *StorageStore {
	s := &StorageStore{data: make(map[string]StorageEntry)}
	b, err := os.ReadFile(storageFile)
	if err == nil {
		json.Unmarshal(b, &s.data)
	}
	return s
}

func (s *StorageStore) save() {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		log.Println("marshal error:", err)
		return
	}
	if err := os.WriteFile(storageFile, b, 0644); err != nil {
		log.Println("write error:", err)
	}
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func main() {
	store := loadStore()
	storageStore := loadStorageStore()

	http.HandleFunc("/cookies", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == http.MethodOptions {
			return
		}

		switch r.Method {
		case http.MethodPost:
			var payload struct {
				Domain  string   `json:"domain"`
				Cookies []Cookie `json:"cookies"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			if payload.Domain == "" {
				http.Error(w, "domain required", http.StatusBadRequest)
				return
			}
			store.mu.Lock()
			store.data[payload.Domain] = payload.Cookies
			store.save()
			store.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)

		case http.MethodGet:
			domain := r.URL.Query().Get("domain")
			if domain == "" {
				http.Error(w, "domain required", http.StatusBadRequest)
				return
			}
			store.mu.Lock()
			cookies := store.data[domain]
			store.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(cookies)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/storage", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == http.MethodOptions {
			return
		}

		switch r.Method {
		case http.MethodPost:
			var payload struct {
				Domain         string            `json:"domain"`
				URL            string            `json:"url"`
				LocalStorage   map[string]string `json:"localStorage"`
				SessionStorage map[string]string `json:"sessionStorage"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			if payload.Domain == "" {
				http.Error(w, "domain required", http.StatusBadRequest)
				return
			}
			storageStore.mu.Lock()
			storageStore.data[payload.Domain] = StorageEntry{
				URL:            payload.URL,
				LocalStorage:   payload.LocalStorage,
				SessionStorage: payload.SessionStorage,
			}
			storageStore.save()
			storageStore.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)

		case http.MethodGet:
			domain := r.URL.Query().Get("domain")
			if domain == "" {
				http.Error(w, "domain required", http.StatusBadRequest)
				return
			}
			storageStore.mu.Lock()
			entry := storageStore.data[domain]
			storageStore.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(entry)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	addr := "127.0.0.1:8787"
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
