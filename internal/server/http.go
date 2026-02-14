package server

import (
	"encoding/json"
	"fileservice/internal/models"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/rs/zerolog"
)

type HTTPServer struct {
	server *http.Server
	Host   string
	Port   uint
	Logger *zerolog.Logger
	// TODO: добавить поле для доступа к бд
}

func NewServer(host string, port uint, logger *zerolog.Logger) *HTTPServer {
	return &HTTPServer{
		Host:   host,
		Port:   port,
		Logger: logger,
	}
}

func (s *HTTPServer) Start() error {
	s.Logger.Info().Msg(color.BlueString("HTTPServer.Start() ") + "Запуск сервера...")

	s.server = &http.Server{}
	s.server.Addr = fmt.Sprintf("%s:%d", s.Host, s.Port)
	s.server.Handler = s.initHandler()

	return s.server.ListenAndServe()
}

func (s *HTTPServer) initHandler() *http.ServeMux {
	s.Logger.Info().Msg(color.BlueString("HTTPServer.initHandler() ") + "Инициализируем обработчики маршрутов...")

	mx := http.NewServeMux()
	mx.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Сервис для загрузки и скачивания файлов")
	})

	mx.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprintf(w, "Not allowed method. Use POST method")
			return
		}

		if !strings.Contains(r.Header.Get("content-type"), "multipart/form-data; boundary=") {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "Not allowed content type. Use multipart/form-data with file-field.")
			return
		}

		file, handler, err := r.FormFile("file")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "Internal server error")
			s.Logger.Error().Err(err)
			return
		}
		defer file.Close()

		buffer := make([]byte, handler.Size)
		file.Read(buffer)

		dst, err := os.Create("download/" + handler.Filename)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "Internal server error")
			s.Logger.Error().Err(err)
			return
		}
		defer dst.Close()

		dst.Write(buffer)

		fmt.Fprintf(w, "File uploaded")
	})

	mx.HandleFunc("/download", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprintf(w, "Not allowed method. Use GET method")
			return
		}

		if r.Header.Get("content-type") != "application/json" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "Content Type not allowed. Send json data with 'Content-Type: application/json'")
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			s.Logger.Error().Err(err).Msg("Проблема при чтение r.Body")
			fmt.Fprintf(w, "Invalid JSON")
			return
		}

		var bodyJson models.RequestJSON
		if err := json.Unmarshal(body, &bodyJson); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "Bad json")
			s.Logger.Error().Err(err).Msg("Проблема при декодирование json-а")
			return
		}

		http.ServeFile(w, r, "download/"+bodyJson.File)
	})

	mx.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprintf(w, "Not allowed method. Use DELETE method")
			return
		}

		if r.Header.Get("content-type") != "application/json" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, "Content Type not allowed. Send json data with 'Content-Type: application/json'")
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			s.Logger.Error().Err(err).Msg("Проблема при чтение r.Body")
			fmt.Fprintf(w, "Invalid JSON")
			return
		}

		var bodyJson models.RequestJSON
		if err := json.Unmarshal(body, &bodyJson); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "Bad json")
			s.Logger.Error().Err(err).Msg("Проблема при декодирование json-а")
			return
		}

		if err := os.Remove("download/" + bodyJson.File); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "File not delete")
			s.Logger.Error().Err(err).Msg("Проблема при удаление файла")
			return
		}

		fmt.Fprintf(w, "File deleted succesful!")
	})

	s.Logger.Info().Msg(color.BlueString("HTTPServer.initHandler() ") + "Обработчики маршрутов инициализированы")
	return mx
}
