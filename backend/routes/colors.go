package routes

const (
	defaultSideAColor = "#ef4444"
	defaultSideBColor = "#3b82f6"
)

func fallbackColor(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
