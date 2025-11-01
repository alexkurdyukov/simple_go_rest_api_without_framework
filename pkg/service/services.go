package service

import "strings"

func ExtractTaskID(urlPath string) string {
	// Ожидаем путь вида "/tasks/123" или "/tasks/123/"
	parts := strings.Split(strings.Trim(urlPath, "/"), "/")

	if len(parts) >= 2 && parts[0] == "tasks" {
		return parts[1]
	}
	return ""
}
