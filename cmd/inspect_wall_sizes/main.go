package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
)

func main() {
	names := []string{
		"74-coin_superieur_gauche.png",
		"72-coin_superieur_droit.png",
		"77-muraille_superieure.png",
		"78-muraille_cote_gauche_et_droit.png",
		"79-muraille_inferieur.png",
	}
	for _, name := range names {
		p := filepath.Join("Original", "map", "firstplan", name)
		f, err := os.Open(p)
		if err != nil {
			fmt.Println(name, "missing", err)
			continue
		}
		cfg, err := png.DecodeConfig(f)
		f.Close()
		if err != nil {
			fmt.Println(name, "decode error", err)
			continue
		}
		fmt.Println(name, cfg.Width, cfg.Height)
	}
}
