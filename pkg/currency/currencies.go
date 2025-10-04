package currency

var SupportedCurrencies = map[string]string{
	"NGN": "Nigerian Naira",
	"USD": "United States Dollar",
	"EUR": "Euro",
	"GBP": "British Pound Sterling",
	"CNY": "Chinese Yuan",
	"INR": "Indian Rupee",
	"GHS": "Ghanaian Cedi",
	"ZAR": "South African Rand",
}

var SupportedCrypto = map[string]string{
	"BTC":  "Bitcoin",
	"ETH":  "Ethereum",
	"USDT": "Tether",
	"USDC": "USD Coin",
}

var CurrencySymbols = map[string]string{
	"NGN": "₦",
	"USD": "$",
	"EUR": "€",
	"GBP": "£",
	"CNY": "¥",
	"INR": "₹",
	"GHS": "₵",
	"ZAR": "R",
	"BTC": "₿",
	"ETH": "Ξ",
	"USDT": "₮",
	"USDC": "$",
}


func IsCrypto(currency string) bool {
	_, exists := SupportedCrypto[currency]
	return exists
}

func IsFiat(currency string) bool {
	_, exist := SupportedCurrencies[currency]
	return exist
}

func GetCurrencySymbol(currency string) string {
	if symbol, exists := CurrencySymbols[currency]; exists {
		return symbol
	}
	return ""
}