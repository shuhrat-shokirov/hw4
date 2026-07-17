package main

import (
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/alif-academy-uz/timer-Khurliman19/internal/db"    // замени "hw4" на module из твоего go.mod
	"github.com/alif-academy-uz/timer-Khurliman19/internal/store" // замени "hw4" на module из твоего go.mod
)

// hostAddr — твой IP в локальной WiFi + порт, чтобы картинки флагов
// открывались и с других устройств в той же сети (см. урок про 0.0.0.0).
// Узнать свой IP: ipconfig (Windows) -> IPv4-адрес адаптера Wi-Fi.
const hostAddr = "http://192.168.20.172:9999"

// Currency — модель для HTTP/шаблона.
type Currency struct {
	Code    string  `json:"code"`
	Flag    string  `json:"flag,omitempty"`
	FlagURL string  `json:"flagUrl,omitempty"`
	Value   float64 `json:"value"`
}

func toStoreCurrency(c Currency) store.Currency {
	flag := c.Flag
	if c.FlagURL != "" {
		flag = c.FlagURL
	}
	return store.Currency{Code: c.Code, Value: c.Value, Flag: flag}
}

func fromStoreCurrency(sc store.Currency) Currency {
	c := Currency{Code: sc.Code, Value: sc.Value}
	if strings.HasPrefix(sc.Flag, "http") {
		c.FlagURL = sc.Flag
	} else {
		c.Flag = sc.Flag
	}
	return c
}

var (
	tmpl          = template.Must(template.ParseFiles("static/index.gohtml"))
	currencyStore store.CurrencyRepo // инициализируется в main()
)

func indexHandler(w http.ResponseWriter, r *http.Request) {
	list, err := currencyStore.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	out := make([]Currency, 0, len(list))
	for _, sc := range list {
		out = append(out, fromStoreCurrency(sc))
	}

	if err := tmpl.Execute(w, out); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func createCurrencyHandler(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-Type")

	switch {
	case strings.HasPrefix(ct, "application/json"):
		createCurrencyJSON(w, r)
	case strings.HasPrefix(ct, "multipart/form-data"):
		createCurrencies(w, r)
	default:
		http.Error(w, "unsupported content-type", http.StatusUnsupportedMediaType)
	}
}

// createCurrencies — форма с загрузкой флага-картинки, сохраняем в базу через currencyStore.
func createCurrencies(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "не удалось разобрать форму", http.StatusBadRequest)
		return
	}

	code := strings.ToUpper(strings.TrimSpace(r.FormValue("code")))
	valueStr := r.FormValue("value")

	if code == "" || valueStr == "" {
		http.Error(w, "code и value обязательны", http.StatusBadRequest)
		return
	}

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		http.Error(w, "value должно быть числом", http.StatusBadRequest)
		return
	}

	req := Currency{Code: code, Value: value}

	filename, err := saveFlagFile(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if filename != "" {
		req.FlagURL = hostAddr + "/images/" + filename
	} else {
		req.Flag = defaultFlag(code)
	}

	// сохраняем в базу
	err = currencyStore.Create(r.Context(), store.Currency{
		Code:  req.Code,
		Value: req.Value,
		Flag:  pick(req.FlagURL, req.Flag),
	})
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func pick(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// saveFlagFile сохраняет загруженный файл в images/ и возвращает только имя файла.
func saveFlagFile(r *http.Request) (string, error) {
	file, header, err := r.FormFile("flag")
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return "", nil
		}
		return "", err
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			log.Println("close uploaded file:", cerr)
		}
	}()

	if err := os.MkdirAll("images", 0o755); err != nil {
		return "", err
	}

	ext := filepath.Ext(header.Filename)
	name := strings.ToLower(strings.TrimSuffix(header.Filename, ext)) + ext
	dstPath := filepath.Join("images", name)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer func() {
		if cerr := dst.Close(); cerr != nil {
			log.Println("close dst file:", cerr)
		}
	}()

	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}

	return name, nil
}

func defaultFlag(code string) string {
	flags := map[string]string{
		"USD": "🇺🇸", "EUR": "🇪🇺", "GBP": "🇬🇧",
		"RUB": "🇷🇺", "UZS": "🇺🇿", "KZT": "🇰🇿",
	}
	if f, ok := flags[code]; ok {
		return f
	}
	return "💱"
}

func deleteCurrencyFormHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(r.PathValue("code"))
	if err := currencyStore.Delete(r.Context(), code); err != nil && !errors.Is(err, store.ErrNotFound) {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func createCurrencyJSON(w http.ResponseWriter, r *http.Request) {
	var c Currency
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	c.Code = strings.ToUpper(c.Code)

	if err := currencyStore.Create(r.Context(), toStoreCurrency(c)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(c); err != nil {
		log.Println("encode response:", err)
	}
}

func listCurrenciesHandler(w http.ResponseWriter, r *http.Request) {
	list, err := currencyStore.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	out := make([]Currency, 0, len(list))
	for _, sc := range list {
		out = append(out, fromStoreCurrency(sc))
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(out); err != nil {
		log.Println("encode response:", err)
	}
}

func getCurrencyHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(r.PathValue("code"))
	sc, err := currencyStore.Get(r.Context(), code)
	if errors.Is(err, store.ErrNotFound) {
		http.Error(w, "currency not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(fromStoreCurrency(sc)); err != nil {
		log.Println("encode response:", err)
	}
}

func updateCurrencyHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(r.PathValue("code"))

	var c Currency
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	c.Code = code

	if err := currencyStore.Update(r.Context(), code, toStoreCurrency(c)); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "currency not found", http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(c); err != nil {
		log.Println("encode response:", err)
	}
}

func deleteCurrencyHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(r.PathValue("code"))
	if err := currencyStore.Delete(r.Context(), code); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "currency not found", http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	dsn := "postgres://postgres:postgres@localhost:5432/lesson_32_db" // подставь свои логин/пароль/базу

	conn, err := db.New(dsn)
	if err != nil {
		log.Fatal("база недоступна: ", err)
	}
	defer conn.Close()

	currencyStore = store.NewRepo(conn)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", indexHandler)
	mux.HandleFunc("POST /currencies", createCurrencyHandler)
	mux.HandleFunc("POST /currencies/{code}/delete", deleteCurrencyFormHandler)

	mux.HandleFunc("GET /currencies", listCurrenciesHandler)
	mux.HandleFunc("GET /currencies/{code}", getCurrencyHandler)
	mux.HandleFunc("PUT /currencies/{code}", updateCurrencyHandler)
	mux.HandleFunc("DELETE /currencies/{code}", deleteCurrencyHandler)

	mux.Handle("GET /images/", http.StripPrefix("/images/", http.FileServer(http.Dir("images"))))

	log.Println("listening on 0.0.0.0:9999")
	log.Fatal(http.ListenAndServe("0.0.0.0:9999", mux))
}
