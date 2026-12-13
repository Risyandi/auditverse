package main

import "os"

func main() {
	host := os.Getenv("DB_HOST")
	_ = host
	_ = os.Getenv("STRIPE_SECRET")
}
