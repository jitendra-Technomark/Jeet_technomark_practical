package models

import "time"

type RateLimiter interface {
	Allow(key string) bool
	Reset(key string)
	GetStats(key string) Stats
}

type Stats struct {
	RequestCount int64     `json:"requestCount"`
	LastRequest  time.Time `json:"lastRequest"`
	Remaining    int64     `json:"remaining"`
}

type Car struct {
	Name     string `json:"name"`
	FuelType string `json:"fuelType"`
}

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Brand interface {
	Car
	User
}

type Registration struct {
}
