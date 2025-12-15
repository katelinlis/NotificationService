package main

import (
	"context"

	"github.com/katelinlis/NotificationService/internal/app"
)

func main() {
	app.StartApp(context.Background())
}
