package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

const (
	minPrice = 99.0
	maxPrice = 20000.0
)

var mtx = sync.Mutex{}

// структура дистанция,прайс за 1 км,прайс за 1 минуту,продолжительность,баланс карты
type Info struct {
	Distance float64 `json:"distance"`

	PricePerKm float64 `json:"pricePerKm"`

	PricePerMinute float64 `json:"pricePerMinute"`

	Duration float64 `json:"duration"`

	BalanceCart float64 `json:"balanceCart"`
}

// считаем сумму и объявляем в рамки минимума и максимум
func (p Info) Summ() float64 {
	price := (p.Distance*p.PricePerKm + p.Duration*p.PricePerMinute) * 20
	if price < minPrice {
		return minPrice
	}
	if price > maxPrice {
		return maxPrice
	}
	return price
}

func payHandler(w http.ResponseWriter, r *http.Request) {
	// если запрос не POST
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var info Info
	// получаем данные
	if err := json.NewDecoder(r.Body).Decode(&info); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Ошибка перевода Json файла: ", err.Error())
		return
	}
	// списываем сумму с карты и проверям хватает ли бюджета
	mtx.Lock()
	sum := info.Summ()
	fmt.Println(sum)
	if info.BalanceCart-sum < 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Недостаточно денег для данной операции"))
		return
	} else {
		info.BalanceCart -= sum
		answer := fmt.Sprintln("Оплата прошла успешно! Баланс: ", info.BalanceCart)
		fmt.Println("Оплата прошла успешно! Баланс: ", info.BalanceCart)
		w.Write([]byte(answer))
	}
	mtx.Unlock()
}
func main() {
	fmt.Println("Запускаю HTTP сервер")
	http.HandleFunc("/pay", payHandler)

	http.ListenAndServe(":9011", nil)
}
