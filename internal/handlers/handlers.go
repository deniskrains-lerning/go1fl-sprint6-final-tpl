package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

const indexFile = "index.html"

const maxUploadSize = 10 << 20

const formFieldName = "myFile"

func Index(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, indexFile)
}

func Upload(w http.ResponseWriter, r *http.Request) {

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, fmt.Sprintf("не удалось разобрать форму: %v", err), http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile(formFieldName)
	if err != nil {
		http.Error(w, fmt.Sprintf("не удалось получить файл из формы: %v", err), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, fmt.Sprintf("не удалось прочитать файл: %v", err), http.StatusInternalServerError)
		return
	}

	converted, err := service.Convert(string(data))
	if err != nil {
		http.Error(w, fmt.Sprintf("не удалось сконвертировать данные: %v", err), http.StatusInternalServerError)
		return
	}

	name := resultFileName(header.Filename)

	out, err := os.Create(name)
	if err != nil {
		http.Error(w, fmt.Sprintf("не удалось создать файл: %v", err), http.StatusInternalServerError)
		return
	}
	defer out.Close()

	if _, err := out.WriteString(converted); err != nil {
		http.Error(w, fmt.Sprintf("не удалось записать данные в файл: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := io.WriteString(w, converted); err != nil {
		http.Error(w, fmt.Sprintf("не удалось отправить ответ: %v", err), http.StatusInternalServerError)
		return
	}
}

func resultFileName(original string) string {
	stamp := time.Now().UTC().String()

	stamp = strings.NewReplacer(":", "-", " ", "_").Replace(stamp)

	return stamp + filepath.Ext(original)
}
