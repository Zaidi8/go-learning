package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"
)

func checkLink(ctx context.Context, url string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	return res.StatusCode, nil
}

type Checker interface {
	Check(ctx context.Context, url string) (int, error)
}
type HTTPChecker struct{}

func (h HTTPChecker) Check(ctx context.Context, url string) (int, error) {
	return checkLink(ctx, url)
}

type Target struct {
	URL string `json:"url"`
}

type Result struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
	Err    string `json:"err"`
}

type Store[K comparable, V any] struct {
	data map[K]V
	sync.Mutex
}

func NewStore[K comparable, V any]() *Store[K, V] {
	return &Store[K, V]{
		data: make(map[K]V),
	}
}

func (s *Store[K, V]) Set(key K, value V) {
	s.Lock()
	defer s.Unlock()
	s.data[key] = value
}

func (s *Store[K, V]) Get(key K) (V, bool) {
	s.Lock()
	defer s.Unlock()
	value, ok := s.data[key]
	return value, ok
}
func (s *Store[K, V]) All() map[K]V {
	s.Lock()
	defer s.Unlock()

	copyMap := make(map[K]V)

	for k, v := range s.data {
		copyMap[k] = v
	}

	return copyMap
}

func main() {

	var c Checker = HTTPChecker{}

	store := NewStore[string, Result]()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /targets", func(w http.ResponseWriter, r *http.Request) {

		var t Target
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		status, err := c.Check(r.Context(), t.URL)
		result := Result{
			URL:    t.URL,
			Status: status,
		}
		if err != nil {
			result.Err = err.Error()
		}
		store.Set(t.URL, result)
		w.WriteHeader(http.StatusCreated)
	})
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		all := store.All()
		results := []Result{}
		for _, r := range all {
			results = append(results, r)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop() // release the ticker when done

		for {
			select {
			case <-ticker.C: // fires every 2s
				all := store.All()
				ch := make(chan Result)
				for _, res := range all {
					go func(url string) {

						status, err := c.Check(ctx, res.URL)
						result := Result{
							URL:    res.URL,
							Status: status,
						}
						if err != nil {
							result.Err = err.Error()
						}
						ch <- result
					}(res.URL)
				}
				for range all {
					result := <-ch
					store.Set(result.URL, result)
				}
			case <-ctx.Done(): // someone cancelled us
				fmt.Println("shutting down")
				return
			}
		}
	}()

	http.ListenAndServe(":8080", mux)
}
