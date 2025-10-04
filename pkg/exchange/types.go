package exchange

import "time"


type ExchangeRate struct {
	From string `json:"from"`
	To string `json:"to"`
	Rate float64 `json:"rate"`
	Timestamp time.Time `json:"timestamp"`
	Source string `json:"source"`
}

type ConversionResult struct {
	Amount float64 `json:"amoubt"`
	From string `json:"from"`
	To string `json:"to"`
	ConvertedAmount float64 `json:"converted_amount"`
	Rate float64 `json:"rate"`
	Timestamp time.Time `json:"timestamp"`
}