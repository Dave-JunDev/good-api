package api

func Healthcheck() map[string]string {
	return map[string]string{"status": "Health check passed"}
}
