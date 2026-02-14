package main

import (
	"fileservice/internal/server"
	"fileservice/pkg/logger"
)

func main() {
	// Инициализируем логер
	logger := logger.NewZerologLogger()

	// TODO: инициализируем соединение с бд
	// TODO: инициализируем сервер
	s := server.NewServer("localhost", 8088, logger)

	// TODO: Запускаем сервер
	s.Start()
	// TODO: обрабатываем Graceful Shutdown
}
