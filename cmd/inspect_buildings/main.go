package main

import (
	"fmt"
	"tactifight/Original/game"
)

func main() {
	m := game.BuildGreekCityMap()
	fmt.Println("Buildings:")
	for _, b := range m.Buildings {
		fmt.Printf("%d @ (%d,%d) collides=%v\n", b.AssetID, b.WorldX/32, b.WorldY/32, b.Collides)
	}
}
