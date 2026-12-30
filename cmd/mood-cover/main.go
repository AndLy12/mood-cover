// Command mood-cover создаёт фрактальное изображение и сохраняет его в формате PNG.
// Параметры генерации можно задать пресетом, файлом JSON и флагами командной строки.
package main

import (
	"image/png"
	"log"
	"moodcover/cmd/internal/benchmark"
	"moodcover/cmd/internal/cli"
	"moodcover/cmd/internal/config"
	"moodcover/cmd/internal/render"
	"os"
	"time"
)

// main собирает конфигурацию, запускает рендер с заданным seed и сохраняет PNG.
func main() {
	start := time.Now()

	args := os.Args[1:]
	if len(args) > 0 && args[0] == "benchmark" {
		if err := benchmark.Execute(args[1:], os.Stderr); err != nil {
			log.Fatal(err)
		}
		return
	}

	resultConfig := config.Default()
	err := cli.ParseTo(args, os.Stderr, &resultConfig)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Начинаю генерацию %d×%d, итераций: %d", resultConfig.Width, resultConfig.Height, resultConfig.Iterations)

	img, err := render.Render(resultConfig)
	if err != nil {
		log.Fatal(err)
	}

	log.Print("Рендер завершён, записываю PNG")
	file, err := os.Create(resultConfig.Output)
	if err != nil {
		log.Fatal(err)
	}

	err = png.Encode(file, img)
	closeErr := file.Close()
	if err != nil {
		log.Fatal(err)
	}
	if closeErr != nil {
		log.Fatal(closeErr)
	}
	log.Printf("PNG сохранён в %s. Общее время работы: %s", resultConfig.Output, time.Since(start))
}
