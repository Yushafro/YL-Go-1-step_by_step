package main

import (
	"fmt"
	"time"

	"github.com/yushafro/YL-Go-step_by_step/dynamic_pricing_system/price"
)

func main() {
	calculator := price.PriceCalculator{
		TrafficClient: &price.RealTrafficClient{},
	}

	price := calculator.CalculatePrice(
		price.TripParameters{Distance: 9, Duration: 20},
		time.Now(),
		price.WeatherData{Condition: price.Snow, WindSpeed: 10},
		55.751244, 37.618423,
	)

	fmt.Printf("Ваша цена: %.0f руб.\n", price)
}
