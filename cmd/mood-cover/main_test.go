package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestCLI запускает собранную программу и проверяет PNG, приоритет флагов над JSON и отказ при неизвестном флаге.
func TestCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "mood-cover")
	// #nosec G204 -- Путь к бинарному файлу формируется тестом во временном каталоге.
	if output, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("сборка: %v\n%s", err, output)
	}

	t.Run("png", func(t *testing.T) {
		cmd := exec.CommandContext(t.Context(), binary, "--width", "96", "--height", "64", "--iterations", "3000", "--seed", "42", "--output", "cover.png")
		cmd.Dir = t.TempDir()
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("запуск: %v\n%s", err, output)
		}
		file, err := os.Open(filepath.Join(cmd.Dir, "cover.png"))
		if err != nil {
			t.Fatalf("открытие PNG: %v\n%s", err, output)
		}
		defer func() {
			fileCloseErr := file.Close()
			if fileCloseErr != nil {
				fmt.Printf("file close error: %v\n", fileCloseErr)
			}
		}()
		img, err := png.Decode(file)
		if err != nil {
			t.Fatalf("декодирование PNG: %v\n%s", err, output)
		}
		if img.Bounds() != image.Rect(0, 0, 96, 64) {
			t.Fatalf("границы %v, ожидалось 96×64", img.Bounds())
		}
		for y := range 64 {
			for x := range 94 {
				r, g, b, a := img.At(x, y).RGBA()
				if r != 0xffff || g != 0xffff || b != 0xffff || a != 0xffff {
					return
				}
			}
		}
		t.Fatal("все пиксели белые")
	})

	t.Run("json_and_flags", func(t *testing.T) {
		dir := t.TempDir()
		data := `{"preset":"focus","width":80,"height":48,"seed":17,"iterations":500,"output":"config.png"}`
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		run := func(name string, args ...string) []byte {
			t.Helper()
			// #nosec G204 -- Запускается собранный тестом бинарник с заранее заданными аргументами.
			cmd := exec.CommandContext(t.Context(), binary, args...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("run %q: %v\n%s", args, err, out)
			}
			pngBytes, err := os.ReadFile(filepath.Join(dir, name)) // #nosec G304 -- Путь к бинарному файлу формируется тестом во временном каталоге.
			if err != nil {
				t.Fatal(err)
			}
			info, err := png.DecodeConfig(bytes.NewReader(pngBytes))
			if err != nil {
				t.Fatal(err)
			}
			if info.Width != 64 || info.Height != 48 {
				t.Fatalf("%s: got %dx%d, want 64x48", name, info.Width, info.Height)
			}
			return pngBytes
		}
		fromJSON := run("config.png", "--config", "settings.json", "--width", "64")
		fromFlags := run("flags.png", "--preset", "focus", "--width", "64", "--height", "48", "--iterations", "500", "--seed", "17", "--output", "flags.png")
		if !bytes.Equal(fromJSON, fromFlags) {
			t.Error("equivalent settings produced different PNGs")
		}
	})

	t.Run("unknown_flag", func(t *testing.T) {
		cmd := exec.CommandContext(t.Context(), binary, "--unknown")
		cmd.Dir = t.TempDir()
		output, err := cmd.CombinedOutput()
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() <= 0 {
			t.Fatalf("ожидался ненулевой код завершения, получено %v\n%s", err, output)
		}
		files, err := filepath.Glob(filepath.Join(cmd.Dir, "*.png"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) > 0 {
			t.Errorf("созданы PNG при ошибке: %v\n%s", files, output)
		}
	})
}
