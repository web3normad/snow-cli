package exchange

import "time"

func ConvertCurrency(amount float64, from, to string) (*ConversionResult, error) {
	rate := getPlaceholderRate(from, to)
	convertedAmount := amount * rate

	return &ConversionResult{
		Amount: amount,
		From: from,
		To: to,
		ConvertedAmount: convertedAmount,
		Rate: rate,
		Timestamp: time.Now(),
	}, nil
}

func GetRate(from, to string) (*ExchangeRate, error) {
	rate := getPlaceholderRate(from, to)

	return &ExchangeRate{
		From: from,
		To: to,
		Rate: rate,
		Timestamp: time.Now(),
		Source: "PlaceholderAPI",
	}, nil
}

func getPlaceholderRate(from, to string) float64 {
	rates := map[string]map[string]float64{
		"NGN": {
			"USD": 0.0024,
			"EUR": 0.0022,
			"GBP": 0.0019,
			"BTC": 0.00000005,

		},

		"USD": {
			"NGN": 1500.0,
			"EUR": 0.91,
			"GBP": 0.78,
			"BTC": 0.000021,
		},
		"EUR": {
			"NGN": 1650.0,
			"USD": 1.1,
			"GBP": 0.86,
			"BTC": 0.000023,
		},
		"GBP": {
			"NGN": 1900.0,
			"USD": 1.28,
			"EUR": 1.16,
			"BTC": 0.000027,
		},
		"BTC": {
			"NGN": 48000000.0,
			"USD": 47000.0,
			"EUR": 43000.0,
			"GBP": 37000.0,
		},
	}

	if fromRates, exists := rates[from]; exists {
		if rate, exists := fromRates[to]; exists {
			return rate
		}
	}
	return 1.0
}
