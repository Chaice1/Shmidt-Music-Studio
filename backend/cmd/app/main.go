package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/Chaice1/Shmidt-Music-Studio/backend/internal/audioengine/resampler"
	"github.com/Chaice1/Shmidt-Music-Studio/backend/internal/audioengine/wav"
)

func main() {

	var path string
	switch len(os.Args) {
	case 1:
		fmt.Print("Путь к WAV-файлу: ")
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				log.Fatal(err)
			}
			log.Fatal("Путь не указан")
		}
		path = strings.Trim(strings.TrimSpace(scanner.Text()), `"`)
	case 2:
		path = os.Args[1]
	default:
		log.Fatal("Укажи один путь к WAV-файлу. Путь с пробелами возьми в кавычки")
	}

	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}

	parser := wav.Parser{}
	audio, err := parser.ParseWav(file)
	closeErr := file.Close()
	if err != nil {
		log.Fatal(err)
	}
	if closeErr != nil {
		log.Fatal(closeErr)
	}

	r := resampler.Resampler{}
	r.Resample(audio)

	encode := wav.Encoder{}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	output, err := encode.EncodeToWav(audio, name)
	if err != nil {
		log.Fatal(err)
	}
	if err := output.Close(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Готово:", output.Name())
}
