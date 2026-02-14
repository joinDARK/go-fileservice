package logger

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/rs/zerolog"
)

func NewZerologLogger() *zerolog.Logger {
	// Инициализируем настройки для логгера
	out := zerolog.ConsoleWriter{
		Out:        os.Stdout,
	}

	// Добавляем обработчик для вывода даты и время
	out.FormatTimestamp = func(i any) string {
		now := time.Now()
		return color.BlackString(now.Format("02.01.2006 15:04:05"))
	}

	// Добавляем обработчик для уровня логирования
	out.FormatLevel = func(i any) string {
		level := strings.ToUpper(fmt.Sprintf("%s", i)[:3])

		switch level {
		case "INF":
			level = color.GreenString(level)
		case "DEB":
			level = color.CyanString(level)
		case "ERR":
			level = color.RedString(level)
		case "WAR":
			level = color.YellowString(level)
		}

		return level + ":"
	}

	// Добавляем форматирование сообщений
	out.FormatMessage = func(i any) string {
		return fmt.Sprintf("%s", i)
	}

	// Инициализируем логгер и возвращаем ссылку на стуктуру
	logger := zerolog.New(out).With().Timestamp().Logger()
	return &logger
}
