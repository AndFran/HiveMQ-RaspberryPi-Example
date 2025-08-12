package internal

import (
	"fmt"
	"math/rand"
)

func GetBrightness() []byte {
	brightness := randInt(1000, 10000)
	return []byte(fmt.Sprintf("%dlux", brightness))
}

func GetTemperature() []byte {
	temperature := randInt(20, 30)
	return []byte(fmt.Sprintf("%d°C", temperature))
}

func randInt(min, max int) int {
	return min + rand.Intn(max-min+1)
}
